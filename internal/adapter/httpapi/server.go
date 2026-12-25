package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"finbot/internal/domain"
	"finbot/internal/text"
	"finbot/internal/webui"
)

const (
	authScheme          = "tma "
	idempotencyHeader   = "Idempotency-Key"
	idempotencyPrefix   = "idempotency:"
	maxBodyBytes        = 1 << 20
	feedbackUnavailable = "feedback_unavailable"
	invalidRequest      = "invalid_request"
	unauthorized        = "unauthorized"
	idempotencyRequired = "idempotency_key_required"
	idempotencyBusy     = "idempotency_in_progress"
	idempotencyConflict = "idempotency_key_conflict"
	assetCacheControl   = "public, max-age=31536000, immutable"
)

type Options struct {
	Token          string
	AuthTTL        time.Duration
	IdempotencyTTL time.Duration
	AdminID        domain.UserID
	Service        Service
	Cache          Cache
	Clock          Clock
	Notifier       Notifier
	Static         fs.FS
}

type Server struct {
	token          string
	authTTL        time.Duration
	idempotencyTTL time.Duration
	adminID        domain.UserID
	svc            Service
	cache          Cache
	clock          Clock
	notify         Notifier
	static         fs.FS
}

type ctxKey int

const userKey ctxKey = 1

type storedResponse struct {
	Pending     bool   `json:"pending,omitempty"`
	RequestHash string `json:"request_hash,omitempty"`
	Status      int    `json:"status,omitempty"`
	Body        []byte `json:"body,omitempty"`
}

func New(opts Options) (*Server, error) {
	opts.Token = strings.TrimSpace(opts.Token)
	if opts.Token == "" {
		return nil, fmt.Errorf("bot token is required")
	}
	if opts.AuthTTL <= 0 {
		return nil, fmt.Errorf("auth ttl must be > 0")
	}
	if opts.IdempotencyTTL <= 0 {
		return nil, fmt.Errorf("idempotency ttl must be > 0")
	}
	if opts.Service == nil {
		return nil, fmt.Errorf("service is required")
	}
	if opts.Cache == nil {
		return nil, fmt.Errorf("cache is required")
	}
	if opts.Clock == nil {
		return nil, fmt.Errorf("clock is required")
	}
	static := opts.Static
	if static == nil {
		embedded, err := webui.FS()
		if err != nil {
			return nil, fmt.Errorf("static files: %w", err)
		}
		static = embedded
	}
	return &Server{
		token:          opts.Token,
		authTTL:        opts.AuthTTL,
		idempotencyTTL: opts.IdempotencyTTL,
		adminID:        opts.AdminID,
		svc:            opts.Service,
		cache:          opts.Cache,
		clock:          opts.Clock,
		notify:         opts.Notifier,
		static:         static,
	}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.Handle("GET /v1/me", s.auth(http.HandlerFunc(s.handleMe)))
	mux.Handle("PATCH /v1/me/locale", s.auth(s.mutate(http.HandlerFunc(s.handleLocale))))
	mux.Handle("GET /v1/totals", s.auth(http.HandlerFunc(s.handleTotals)))
	mux.Handle("GET /v1/banks", s.auth(http.HandlerFunc(s.handleListBanks)))
	mux.Handle("GET /v1/banks/{id}", s.auth(http.HandlerFunc(s.handleGetBank)))
	mux.Handle("POST /v1/banks", s.auth(s.mutate(http.HandlerFunc(s.handleCreateBank))))
	mux.Handle("PATCH /v1/banks/{id}", s.auth(s.mutate(http.HandlerFunc(s.handlePatchBank))))
	mux.Handle("DELETE /v1/banks/{id}", s.auth(s.mutate(http.HandlerFunc(s.handleDeleteBank))))
	mux.Handle("POST /v1/banks/{id}/add", s.auth(s.mutate(http.HandlerFunc(s.handleAdd))))
	mux.Handle("POST /v1/banks/{id}/spend", s.auth(s.mutate(http.HandlerFunc(s.handleSpend))))
	mux.Handle("POST /v1/banks/{id}/set", s.auth(s.mutate(http.HandlerFunc(s.handleSet))))
	mux.Handle("POST /v1/transfers/quote", s.auth(http.HandlerFunc(s.handleQuote)))
	mux.Handle("POST /v1/transfers", s.auth(s.mutate(http.HandlerFunc(s.handleTransfer))))
	mux.Handle("GET /v1/automations", s.auth(http.HandlerFunc(s.handleListAutomations)))
	mux.Handle("GET /v1/automations/{id}", s.auth(http.HandlerFunc(s.handleGetAutomation)))
	mux.Handle("POST /v1/automations", s.auth(s.mutate(http.HandlerFunc(s.handleCreateAutomation))))
	mux.Handle("POST /v1/automations/{id}/reset", s.auth(s.mutate(http.HandlerFunc(s.handleResetAutomation))))
	mux.Handle("DELETE /v1/automations/{id}", s.auth(s.mutate(http.HandlerFunc(s.handleDeleteAutomation))))
	mux.Handle("POST /v1/automations/{id}/preview", s.auth(http.HandlerFunc(s.handlePreviewAutomation)))
	mux.Handle("POST /v1/automations/{id}/run", s.auth(s.mutate(http.HandlerFunc(s.handleRunAutomation))))
	mux.Handle("POST /v1/feedback", s.auth(s.mutate(http.HandlerFunc(s.handleFeedback))))
	mux.Handle("/", s.staticHandler())
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	writeBytes(w, []byte("ok"))
}

func (s *Server) staticHandler() http.Handler {
	files := http.FileServerFS(s.static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") || r.URL.Path == "/health" {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name != "" {
			file, err := s.static.Open(name)
			if err == nil {
				info, statErr := file.Stat()
				closeErr := file.Close()
				if statErr == nil && closeErr == nil && !info.IsDir() {
					if strings.HasPrefix(name, "assets/") {
						w.Header().Set("Cache-Control", assetCacheControl)
					}
					files.ServeHTTP(w, r)
					return
				}
			}
		}
		s.serveIndex(w, r)
	})
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	file, err := s.static.Open("index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			slog.Error("close index", slog.Any("err", cerr))
		}
	}()
	info, err := file.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	seeker, ok := file.(io.ReadSeeker)
	if !ok {
		http.Error(w, "static file is not seekable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "index.html", info.ModTime(), seeker)
}

func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := bearerInitData(r.Header.Get("Authorization"))
		if !ok {
			writeAPIError(w, apiError{Status: http.StatusUnauthorized, Code: unauthorized})
			return
		}
		user, err := validateInitData(raw, s.token, s.clock.Now(), s.authTTL)
		if err != nil {
			writeAPIError(w, apiError{Status: http.StatusUnauthorized, Code: unauthorized})
			return
		}
		if _, err := s.svc.UpsertUser(r.Context(), user.ID, user.Username); err != nil {
			slog.Error("upsert user", slog.Any("err", err), slog.Int64("user_id", int64(user.ID)))
			writeMappedError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, user)))
	})
}

func (s *Server) mutate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(r.Header.Get(idempotencyHeader))
		if key == "" {
			writeAPIError(w, apiError{Status: http.StatusBadRequest, Code: idempotencyRequired})
			return
		}
		user := currentUser(r)
		storeKey := idempotencyPrefix + strconv.FormatInt(int64(user.ID), 10) + ":" + key
		rawBody, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
		if err != nil {
			writeAPIError(w, apiError{Status: http.StatusBadRequest, Code: invalidRequest})
			return
		}
		if len(rawBody) > maxBodyBytes {
			writeAPIError(w, apiError{Status: http.StatusBadRequest, Code: invalidRequest})
			return
		}
		if cerr := r.Body.Close(); cerr != nil {
			slog.Error("close body", slog.Any("err", cerr))
		}
		r.Body = io.NopCloser(bytes.NewReader(rawBody))
		reqHash := requestFingerprint(r.Method, r.URL.Path, rawBody)
		if replayed, done := s.replay(w, r, storeKey, reqHash); done || replayed {
			return
		}

		pending, err := json.Marshal(storedResponse{Pending: true, RequestHash: reqHash})
		if err != nil {
			slog.Error("idempotency pending", slog.Any("err", err))
			writeAPIError(w, apiError{Status: http.StatusInternalServerError, Code: "internal"})
			return
		}
		claimed, err := s.cache.SetNX(r.Context(), storeKey, pending, s.idempotencyTTL)
		if err != nil {
			slog.Error("idempotency setnx", slog.Any("err", err))
			writeAPIError(w, apiError{Status: http.StatusInternalServerError, Code: "internal"})
			return
		}
		if !claimed {
			if replayed, done := s.replay(w, r, storeKey, reqHash); done || replayed {
				return
			}
			writeAPIError(w, apiError{Status: http.StatusConflict, Code: idempotencyBusy})
			return
		}

		rec := &captureWriter{header: make(http.Header), status: http.StatusOK}
		next.ServeHTTP(rec, r)
		body := rec.body.Bytes()
		stored, err := json.Marshal(storedResponse{RequestHash: reqHash, Status: rec.status, Body: body})
		if err != nil {
			slog.Error("idempotency encode", slog.Any("err", err))
		} else if err := s.cache.Set(r.Context(), storeKey, stored, s.idempotencyTTL); err != nil {
			slog.Error("idempotency set", slog.Any("err", err))
		}
		copyHeader(w.Header(), rec.header)
		w.WriteHeader(rec.status)
		writeBytes(w, body)
	})
}

func (s *Server) replay(w http.ResponseWriter, r *http.Request, storeKey, reqHash string) (bool, bool) {
	raw, ok, err := s.cache.Get(r.Context(), storeKey)
	if err != nil {
		slog.Error("idempotency get", slog.Any("err", err))
		writeAPIError(w, apiError{Status: http.StatusInternalServerError, Code: "internal"})
		return false, true
	}
	if !ok {
		return false, false
	}
	var stored storedResponse
	if err := json.Unmarshal(raw, &stored); err != nil {
		return false, false
	}
	if stored.RequestHash != "" && stored.RequestHash != reqHash {
		writeAPIError(w, apiError{Status: http.StatusConflict, Code: idempotencyConflict})
		return true, true
	}
	if stored.Pending || stored.Status == 0 {
		writeAPIError(w, apiError{Status: http.StatusConflict, Code: idempotencyBusy})
		return true, true
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(stored.Status)
	writeBytes(w, stored.Body)
	return true, true
}

func requestFingerprint(method, path string, body []byte) string {
	sum := sha256.Sum256([]byte(method + "\n" + path + "\n" + string(body)))
	return hex.EncodeToString(sum[:])
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	profile, err := s.svc.Profile(r.Context(), currentUser(r).ID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, meBody{
		Locale:          profile.Locale,
		LastCurrency:    profile.LastCurrency,
		Plan:            profile.Plan,
		TrialEndsAt:     profile.TrialEndsAt,
		DiscountPercent: profile.DiscountPercent,
		Access:          profile.Access,
	})
}

func (s *Server) handleLocale(w http.ResponseWriter, r *http.Request) {
	var body localeBody
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.svc.SetLocale(r.Context(), currentUser(r).ID, body.Locale); err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, localeBody{Locale: body.Locale})
}

func (s *Server) handleTotals(w http.ResponseWriter, r *http.Request) {
	totals, err := s.svc.Total(r.Context(), currentUser(r).ID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	out := make([]totalBody, 0, len(totals))
	for _, row := range totals {
		out = append(out, totalBody{Currency: row.Currency, AmountCents: row.Amount})
	}
	writeJSON(w, http.StatusOK, totalsBody{Totals: out})
}

func (s *Server) handleListBanks(w http.ResponseWriter, r *http.Request) {
	banks, err := s.svc.List(r.Context(), currentUser(r).ID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	out := make([]bankBody, 0, len(banks))
	for _, bank := range banks {
		out = append(out, bankJSON(bank))
	}
	writeJSON(w, http.StatusOK, banksBody{Banks: out})
}

func (s *Server) handleGetBank(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	bank, err := s.svc.Get(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bankJSON(bank))
}

func (s *Server) handleCreateBank(w http.ResponseWriter, r *http.Request) {
	var body createBankBody
	if !decodeJSON(w, r, &body) {
		return
	}
	bank, err := s.svc.CreateBank(r.Context(), currentUser(r).ID, body.Name, body.IncludeInTotal, body.Currency)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, bankJSON(bank))
}

func (s *Server) handlePatchBank(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body patchBankBody
	if !decodeJSON(w, r, &body) {
		return
	}
	userID := currentUser(r).ID
	if body.Name == nil && body.IncludeInTotal == nil {
		bank, err := s.svc.Get(r.Context(), userID, id)
		if err != nil {
			writeMappedError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, bankJSON(bank))
		return
	}
	bank, err := s.svc.UpdateBank(r.Context(), userID, id, body.Name, body.IncludeInTotal)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bankJSON(bank))
}

func (s *Server) handleDeleteBank(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.svc.Delete(r.Context(), currentUser(r).ID, id); err != nil {
		writeMappedError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	s.handleMoney(w, r, s.svc.Add)
}

func (s *Server) handleSpend(w http.ResponseWriter, r *http.Request) {
	s.handleMoney(w, r, s.svc.Spend)
}

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request) {
	s.handleMoney(w, r, s.svc.Set)
}

func (s *Server) handleMoney(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, domain.UserID, int64, string, domain.Money) (domain.Bank, error),
) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body moneyBody
	if !decodeJSON(w, r, &body) {
		return
	}
	bank, err := fn(r.Context(), currentUser(r).ID, id, body.Currency, body.AmountCents)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bankJSON(bank))
}

func (s *Server) handleQuote(w http.ResponseWriter, r *http.Request) {
	var body transferBody
	if !decodeJSON(w, r, &body) {
		return
	}
	userID := currentUser(r).ID
	from, err := s.svc.Get(r.Context(), userID, body.FromBankID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	if _, err := s.svc.Get(r.Context(), userID, body.ToBankID); err != nil {
		writeMappedError(w, err)
		return
	}
	source, err := domain.ParseCurrency(body.FromCurrency)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	if _, ok := from.Amount(source); !ok {
		writeMappedError(w, domain.ErrCurrencyNotInBank)
		return
	}
	dest, label, err := s.svc.Convert(r.Context(), body.FromCurrency, body.ToCurrency, body.AmountCents)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quoteBody{DestCents: dest, RateLabel: label})
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var body transferBody
	if !decodeJSON(w, r, &body) {
		return
	}
	var confirmed domain.Money
	if body.ConfirmedDestCents != nil {
		confirmed = *body.ConfirmedDestCents
	}
	from, to, err := s.svc.Transfer(
		r.Context(),
		currentUser(r).ID,
		body.FromBankID,
		body.ToBankID,
		body.FromCurrency,
		body.ToCurrency,
		body.AmountCents,
		confirmed,
	)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transferResultBody{From: bankJSON(from), To: bankJSON(to)})
}

func (s *Server) handleListAutomations(w http.ResponseWriter, r *http.Request) {
	automations, err := s.svc.ListAutomations(r.Context(), currentUser(r).ID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	out := make([]automationBody, 0, len(automations))
	for _, automation := range automations {
		out = append(out, automationJSON(automation))
	}
	writeJSON(w, http.StatusOK, automationsBody{Automations: out})
}

func (s *Server) handleGetAutomation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	automation, err := s.svc.GetAutomation(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, automationJSON(automation))
}

func (s *Server) handleCreateAutomation(w http.ResponseWriter, r *http.Request) {
	var body createAutomationBody
	if !decodeJSON(w, r, &body) {
		return
	}
	automation, err := s.svc.CreateAutomation(r.Context(), currentUser(r).ID, body.Name, stepsFromJSON(body.Steps))
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, automationJSON(automation))
}

func (s *Server) handleResetAutomation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body resetAutomationBody
	if !decodeJSON(w, r, &body) {
		return
	}
	automation, err := s.svc.ResetAutomation(r.Context(), currentUser(r).ID, id, stepsFromJSON(body.Steps))
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, automationJSON(automation))
}

func (s *Server) handleDeleteAutomation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.svc.DeleteAutomation(r.Context(), currentUser(r).ID, id); err != nil {
		writeMappedError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePreviewAutomation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	userID := currentUser(r).ID
	automation, err := s.svc.GetAutomation(r.Context(), userID, id)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	lines := make([]previewLineBody, 0, len(automation.Steps))
	for _, step := range automation.Steps {
		line := previewLineBody{
			Kind:        step.Kind,
			BankID:      step.BankID,
			Currency:    step.Currency,
			AmountCents: step.AmountCents,
		}
		bank, bankErr := s.svc.Get(r.Context(), userID, step.BankID)
		switch {
		case bankErr == nil:
			line.BankName = bank.Name
			if amount, found := bank.Amount(step.Currency); found {
				line.BalanceCents = amount
			}
		case errors.Is(bankErr, domain.ErrBankNotFound):
			line.MissingBank = true
		default:
			writeMappedError(w, bankErr)
			return
		}
		if step.Kind == domain.AutomationKindFill && bankErr == nil {
			_, shortfall, previewErr := s.svc.PreviewFill(
				r.Context(), userID, step.BankID, step.Currency, step.AmountCents,
			)
			if previewErr != nil {
				writeMappedError(w, previewErr)
				return
			}
			line.ShortfallCents = &shortfall
		}
		lines = append(lines, line)
	}
	writeJSON(w, http.StatusOK, previewBody{ID: automation.ID, Name: automation.Name, Lines: lines})
}

func (s *Server) handleRunAutomation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	automation, results, err := s.svc.Run(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	out := make([]runResultBody, 0, len(results))
	for _, row := range results {
		out = append(out, runResultBody{
			Kind:        row.Kind,
			BankName:    row.BankName,
			Currency:    row.Currency,
			AmountCents: row.Amount,
			BeforeCents: row.Before,
			AfterCents:  row.After,
		})
	}
	writeJSON(w, http.StatusOK, runBody{Automation: automationJSON(automation), Results: out})
}

func (s *Server) handleFeedback(w http.ResponseWriter, r *http.Request) {
	var body feedbackBody
	if !decodeJSON(w, r, &body) {
		return
	}
	bodyText := strings.TrimSpace(body.Body)
	if bodyText == "" {
		writeAPIError(w, apiError{Status: http.StatusBadRequest, Code: invalidRequest})
		return
	}
	if s.adminID == 0 || s.notify == nil {
		writeAPIError(w, apiError{Status: http.StatusServiceUnavailable, Code: feedbackUnavailable})
		return
	}
	user := currentUser(r)
	msg := text.FeedbackForward(int64(user.ID), user.Username, bodyText)
	if err := s.notify.Notify(r.Context(), s.adminID, msg); err != nil {
		slog.Error("feedback", slog.Any("err", err))
		writeAPIError(w, apiError{Status: http.StatusInternalServerError, Code: "internal"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

func stepsFromJSON(steps []automationStepBody) []domain.AutomationStep {
	out := make([]domain.AutomationStep, 0, len(steps))
	for _, step := range steps {
		out = append(out, domain.AutomationStep{
			Kind:        step.Kind,
			BankID:      step.BankID,
			Currency:    step.Currency,
			AmountCents: step.AmountCents,
		})
	}
	return out
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	defer func() {
		if err := r.Body.Close(); err != nil {
			slog.Error("close body", slog.Any("err", err))
		}
	}()
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		writeAPIError(w, apiError{Status: http.StatusBadRequest, Code: invalidRequest})
		return false
	}
	if dec.More() {
		writeAPIError(w, apiError{Status: http.StatusBadRequest, Code: invalidRequest})
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeAPIError(w, apiError{Status: http.StatusNotFound, Code: "not_found"})
		return 0, false
	}
	return id, true
}

func currentUser(r *http.Request) initUser {
	user, ok := r.Context().Value(userKey).(initUser)
	if !ok {
		return initUser{}
	}
	return user
}

func writeBytes(w http.ResponseWriter, body []byte) {
	if _, err := w.Write(body); err != nil {
		slog.Error("write response", slog.Any("err", err))
	}
}

func bearerInitData(header string) (string, bool) {
	header = strings.TrimSpace(header)
	if !strings.HasPrefix(strings.ToLower(header), authScheme) {
		return "", false
	}
	raw := strings.TrimSpace(header[len(authScheme):])
	if raw == "" {
		return "", false
	}
	return raw, true
}

type captureWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
	wrote  bool
}

func (c *captureWriter) Header() http.Header {
	return c.header
}

func (c *captureWriter) Write(p []byte) (int, error) {
	if !c.wrote {
		c.WriteHeader(http.StatusOK)
	}
	n, err := c.body.Write(p)
	if err != nil {
		return n, fmt.Errorf("capture write: %w", err)
	}
	return n, nil
}

func (c *captureWriter) WriteHeader(status int) {
	if c.wrote {
		return
	}
	c.wrote = true
	c.status = status
}

func copyHeader(dst, src http.Header) {
	for key, values := range src {
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}
