package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/httpapi/mocks"
	"finbot/internal/domain"
)

const (
	testUserID  domain.UserID = 42
	otherUserID domain.UserID = 99
	testBankID  int64         = 7
)

var anyCtx = mock.Anything

func TestUnauthenticatedCallIs401(t *testing.T) {
	h := newTestAPI(t, testDeps{})
	req := httptest.NewRequest(http.MethodGet, "/v1/banks", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, "unauthorized", decodeCode(t, rec.Body))
}

func TestValidInitDataListsBanks(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	svc.EXPECT().List(anyCtx, testUserID).Return([]domain.Bank{{
		ID:             testBankID,
		UserID:         testUserID,
		Name:           "Holiday",
		IncludeInTotal: true,
		Balances:       []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 1000}},
	}}, nil)

	h := newTestAPI(t, testDeps{svc: svc, cache: cache, clock: clock})
	req := signedRequest(t, http.MethodGet, "/v1/banks", nil, now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Banks []struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			Balances []struct {
				Currency    string `json:"currency"`
				AmountCents int64  `json:"amount_cents"`
			} `json:"balances"`
		} `json:"banks"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Banks, 1)
	require.Equal(t, "Holiday", body.Banks[0].Name)
	require.Equal(t, int64(1000), body.Banks[0].Balances[0].AmountCents)
}

func TestTotalsReturnsGroupedJSON(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	svc.EXPECT().Total(anyCtx, testUserID).Return([]domain.CurrencyTotal{
		{Currency: domain.CurrencyUSD, Amount: 1000},
		{Currency: "UAH", Amount: 2500},
	}, nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: mocks.NewMockCache(t)})
	req := signedRequest(t, http.MethodGet, "/v1/totals", nil, now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var body totalsBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, []totalBody{
		{Currency: domain.CurrencyUSD, AmountCents: 1000},
		{Currency: "UAH", AmountCents: 2500},
	}, body.Totals)
}

func TestTotalsEmptyIsUSDZero(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	svc.EXPECT().Total(anyCtx, testUserID).Return([]domain.CurrencyTotal{
		{Currency: domain.CurrencyUSD, Amount: 0},
	}, nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: mocks.NewMockCache(t)})
	req := signedRequest(t, http.MethodGet, "/v1/totals", nil, now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"totals":[{"currency":"USD","amount_cents":0}]}`, rec.Body.String())
}

func TestGetBankHidesAnotherUsersBank(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	svc.EXPECT().Get(anyCtx, testUserID, testBankID).Return(domain.Bank{}, domain.ErrBankNotFound)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: mocks.NewMockCache(t)})
	req := signedRequest(t, http.MethodGet, "/v1/banks/7", nil, now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Equal(t, "bank_not_found", decodeCode(t, rec.Body))
}

func TestAddRequiresIdempotencyKey(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: mocks.NewMockCache(t)})
	req := signedRequest(t, http.MethodPost, "/v1/banks/7/add", []byte(`{"currency":"USD","amount_cents":100}`), now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "idempotency_key_required", decodeCode(t, rec.Body))
}

func TestAddAppliesOnceAndReplaysIdempotencyKey(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	bank := domain.Bank{
		ID:       testBankID,
		Name:     "Holiday",
		Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 1100}},
	}

	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:add-1").Return(nil, false, nil).Once()
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:add-1", mock.Anything, time.Hour).Return(true, nil).Once()
	svc.EXPECT().Add(anyCtx, testUserID, testBankID, "USD", domain.Money(100)).Return(bank, nil).Once()
	cache.EXPECT().Set(anyCtx, "idempotency:42:add-1", mock.Anything, time.Hour).Return(nil).Once()

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache, idempotencyTTL: time.Hour})
	body := []byte(`{"currency":"USD","amount_cents":100}`)
	req := signedRequest(t, http.MethodPost, "/v1/banks/7/add", body, now)
	req.Header.Set("Idempotency-Key", "add-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	first := rec.Body.Bytes()

	stored := mustStore(t, rec.Code, first)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:add-1").Return(stored, true, nil).Once()

	req = signedRequest(t, http.MethodPost, "/v1/banks/7/add", body, now)
	req.Header.Set("Idempotency-Key", "add-1")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, string(first), rec.Body.String())
}

func TestPendingIdempotencyKeyReturnsInProgress(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	body := []byte(`{"currency":"USD","amount_cents":100}`)
	pending, err := json.Marshal(storedResponse{
		Pending:     true,
		RequestHash: requestFingerprint(http.MethodPost, "/v1/banks/7/add", body),
	})
	require.NoError(t, err)

	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:add-pending").Return(pending, true, nil).Once()

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	req := signedRequest(t, http.MethodPost, "/v1/banks/7/add", body, now)
	req.Header.Set("Idempotency-Key", "add-pending")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "idempotency_in_progress", decodeCode(t, rec.Body))
	require.True(t, svc.AssertNotCalled(t, "Add"))
}

func TestMutatingBodyOverMaxBytesIsInvalidRequest(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	req := signedRequest(t, http.MethodPost, "/v1/banks/7/add", bytes.Repeat([]byte("a"), maxBodyBytes+1), now)
	req.Header.Set("Idempotency-Key", "add-big")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "invalid_request", decodeCode(t, rec.Body))
	require.True(t, cache.AssertNotCalled(t, "Get"))
	require.True(t, cache.AssertNotCalled(t, "SetNX"))
	require.True(t, svc.AssertNotCalled(t, "Add"))
}

func TestQuoteRequiresSourceCurrencyOnBank(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	svc.EXPECT().Get(anyCtx, testUserID, int64(1)).Return(domain.Bank{
		ID:       1,
		Name:     "Holiday",
		Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 1000}},
	}, nil)
	svc.EXPECT().Get(anyCtx, testUserID, int64(2)).Return(domain.Bank{
		ID:       2,
		Name:     "Gifts",
		Balances: []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 0}},
	}, nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: mocks.NewMockCache(t)})
	payload := []byte(`{"from_bank_id":1,"from_currency":"EUR","to_bank_id":2,"to_currency":"EUR","amount_cents":100}`)
	req := signedRequest(t, http.MethodPost, "/v1/transfers/quote", payload, now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "currency_not_in_bank", decodeCode(t, rec.Body))
}

func TestIdempotencyKeyConflictOnDifferentBody(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	firstBody := []byte(`{"currency":"USD","amount_cents":100}`)
	stored, err := json.Marshal(storedResponse{
		RequestHash: requestFingerprint(http.MethodPost, "/v1/banks/7/add", firstBody),
		Status:      http.StatusOK,
		Body:        []byte(`{"id":7}`),
	})
	require.NoError(t, err)

	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:add-1").Return(stored, true, nil).Once()

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	req := signedRequest(t, http.MethodPost, "/v1/banks/7/add", []byte(`{"currency":"USD","amount_cents":200}`), now)
	req.Header.Set("Idempotency-Key", "add-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "idempotency_key_conflict", decodeCode(t, rec.Body))
}

func TestPatchBankUpdatesNameAndIncludeTogether(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	name := "Trips"
	include := false
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:patch-1").Return(nil, false, nil)
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:patch-1", mock.Anything, 24*time.Hour).Return(true, nil)
	svc.EXPECT().UpdateBank(anyCtx, testUserID, testBankID, mock.MatchedBy(func(got *string) bool {
		return got != nil && *got == name
	}), mock.MatchedBy(func(got *bool) bool {
		return got != nil && *got == include
	})).Return(domain.Bank{
		ID:             testBankID,
		Name:           name,
		IncludeInTotal: include,
		Balances:       []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}},
	}, nil)
	cache.EXPECT().Set(anyCtx, "idempotency:42:patch-1", mock.Anything, 24*time.Hour).Return(nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	req := signedRequest(t, http.MethodPatch, "/v1/banks/7", []byte(`{"name":"Trips","include_in_total":false}`), now)
	req.Header.Set("Idempotency-Key", "patch-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"name":"Trips"`)
}

func TestQuoteMovedMapsError(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:fx-1").Return(nil, false, nil)
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:fx-1", mock.Anything, 24*time.Hour).Return(true, nil)
	svc.EXPECT().Transfer(
		anyCtx, testUserID, int64(1), int64(2), "USD", "UAH", domain.Money(1000), domain.Money(30000),
	).Return(domain.Bank{}, domain.Bank{}, &domain.QuoteMovedError{DestCents: 31000, RateLabel: "31"})
	cache.EXPECT().Set(anyCtx, "idempotency:42:fx-1", mock.Anything, 24*time.Hour).Return(nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	payload := []byte(`{"from_bank_id":1,"from_currency":"USD","to_bank_id":2,"to_currency":"UAH","amount_cents":1000,"confirmed_dest_cents":30000}`)
	req := signedRequest(t, http.MethodPost, "/v1/transfers", payload, now)
	req.Header.Set("Idempotency-Key", "fx-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Equal(t, "quote_moved", decodeCode(t, rec.Body))
}

type testDeps struct {
	svc            Service
	cache          Cache
	clock          Clock
	notify         Notifier
	adminID        domain.UserID
	idempotencyTTL time.Duration
}

func newTestAPI(t *testing.T, deps testDeps) http.Handler {
	t.Helper()
	if deps.svc == nil {
		deps.svc = mocks.NewMockService(t)
	}
	if deps.cache == nil {
		deps.cache = mocks.NewMockCache(t)
	}
	if deps.clock == nil {
		deps.clock = mocks.NewMockClock(t)
	}
	if deps.idempotencyTTL == 0 {
		deps.idempotencyTTL = 24 * time.Hour
	}
	api, err := New(Options{
		Token:          testBotToken,
		AuthTTL:        24 * time.Hour,
		IdempotencyTTL: deps.idempotencyTTL,
		AdminID:        deps.adminID,
		Service:        deps.svc,
		Cache:          deps.cache,
		Clock:          deps.clock,
		Notifier:       deps.notify,
	})
	require.NoError(t, err)
	return api.Handler()
}

func signedRequest(t *testing.T, method, path string, body []byte, now time.Time) *http.Request {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Authorization", "tma "+signInitData(t, testBotToken, now, `{"id":42,"username":"alice"}`))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func decodeCode(t *testing.T, body *bytes.Buffer) string {
	t.Helper()
	var payload struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(body.Bytes(), &payload))
	return payload.Code
}

func mustStore(t *testing.T, status int, body []byte) []byte {
	t.Helper()
	raw, err := json.Marshal(storedResponse{
		Status: status,
		Body:   body,
	})
	require.NoError(t, err)
	return raw
}

func TestHealthReturns200(t *testing.T) {
	h := newTestAPI(t, testDeps{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "ok", rec.Body.String())
}

func TestMiniAppShell(t *testing.T) {
	h := newTestAPI(t, testDeps{})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Header().Get("Content-Type"), "text/html")
	require.Contains(t, rec.Body.String(), "Finbot")
}

func TestMiniAppShellDoesNotRequireAuth(t *testing.T) {
	h := newTestAPI(t, testDeps{})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotContains(t, rec.Body.String(), `"code"`)
}

func TestUnknownAPIPathIsNotFound(t *testing.T) {
	h := newTestAPI(t, testDeps{})
	req := httptest.NewRequest(http.MethodGet, "/v1/missing", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestPatchLocaleWritesUsersLocale(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:locale-1").Return(nil, false, nil)
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:locale-1", mock.Anything, 24*time.Hour).Return(true, nil)
	svc.EXPECT().SetLocale(anyCtx, testUserID, domain.LocaleRU).Return(nil)
	cache.EXPECT().Set(anyCtx, "idempotency:42:locale-1", mock.Anything, 24*time.Hour).Return(nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	req := signedRequest(t, http.MethodPatch, "/v1/me/locale", []byte(`{"locale":"ru"}`), now)
	req.Header.Set("Idempotency-Key", "locale-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"locale":"ru"}`, rec.Body.String())
}

func TestHTTPAddDoesNotNotifyChat(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:add-silent").Return(nil, false, nil)
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:add-silent", mock.Anything, 24*time.Hour).Return(true, nil)
	svc.EXPECT().Add(anyCtx, testUserID, testBankID, "USD", domain.Money(1500)).Return(domain.Bank{
		ID:             testBankID,
		UserID:         testUserID,
		Name:           "Holiday",
		IncludeInTotal: true,
		Balances:       []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 1500}},
	}, nil)
	cache.EXPECT().Set(anyCtx, "idempotency:42:add-silent", mock.Anything, 24*time.Hour).Return(nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache, notify: notify, adminID: 99})
	req := signedRequest(t, http.MethodPost, "/v1/banks/7/add", []byte(`{"currency":"USD","amount_cents":1500}`), now)
	req.Header.Set("Idempotency-Key", "add-silent")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, notify.AssertNotCalled(t, "Notify"))
}

func TestFeedbackForwardsToAdmin(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:fb-1").Return(nil, false, nil)
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:fb-1", mock.Anything, 24*time.Hour).Return(true, nil)
	notify.EXPECT().Notify(anyCtx, domain.UserID(99), "Feedback from 42 (@alice):\n\nplease add history").Return(nil)
	cache.EXPECT().Set(anyCtx, "idempotency:42:fb-1", mock.Anything, 24*time.Hour).Return(nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache, notify: notify, adminID: 99})
	req := signedRequest(t, http.MethodPost, "/v1/feedback", []byte(`{"body":"please add history"}`), now)
	req.Header.Set("Idempotency-Key", "fb-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"status":"sent"}`, rec.Body.String())
}

func TestFeedbackUnavailableWhenAdminUnset(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	cache := mocks.NewMockCache(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	cache.EXPECT().Get(anyCtx, "idempotency:42:fb-off").Return(nil, false, nil)
	cache.EXPECT().SetNX(anyCtx, "idempotency:42:fb-off", mock.Anything, 24*time.Hour).Return(true, nil)
	cache.EXPECT().Set(anyCtx, "idempotency:42:fb-off", mock.Anything, 24*time.Hour).Return(nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: cache})
	req := signedRequest(t, http.MethodPost, "/v1/feedback", []byte(`{"body":"hello"}`), now)
	req.Header.Set("Idempotency-Key", "fb-off")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	require.Equal(t, "feedback_unavailable", decodeCode(t, rec.Body))
}

func TestMeUsesProfile(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	svc := mocks.NewMockService(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	svc.EXPECT().UpsertUser(anyCtx, testUserID, "alice").Return(domain.User{TelegramID: testUserID}, nil)
	svc.EXPECT().Profile(anyCtx, testUserID).Return(domain.Profile{
		Locale:       domain.LocaleEN,
		LastCurrency: domain.CurrencyUSD,
		Plan:         domain.PlanTrial,
		TrialEndsAt:  now.Add(24 * time.Hour),
		Access:       domain.AccessFull,
	}, nil)

	h := newTestAPI(t, testDeps{svc: svc, clock: clock, cache: mocks.NewMockCache(t)})
	req := signedRequest(t, http.MethodGet, "/v1/me", nil, now)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"locale":"en"`)
}

var _ = context.Background
var _ = otherUserID
