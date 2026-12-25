//go:build integration

package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/clock"
	"finbot/internal/adapter/fx"
	"finbot/internal/adapter/httpapi/mocks"
	"finbot/internal/adapter/postgres"
	"finbot/internal/adapter/rediscache"
	"finbot/internal/domain"
	"finbot/internal/service"
)

const (
	defaultPostgresURL = "postgres://finbot:finbot@127.0.0.1:5432/finbot_test?sslmode=disable"
	defaultRedisURL    = "redis://:finbot@127.0.0.1:6379/0"
	userA              = domain.UserID(42)
	userB              = domain.UserID(99)
)

func TestHTTPHealthOK(t *testing.T) {
	api := startAPI(t)
	resp := api.do(t, http.MethodGet, "/health", 0, "", nil)
	require.Equal(t, http.StatusOK, resp.Status)
	require.Equal(t, "ok", string(resp.Body))
}

func TestHTTPServesMiniAppShell(t *testing.T) {
	api := startAPI(t)
	resp := api.do(t, http.MethodGet, "/", 0, "", nil)
	require.Equal(t, http.StatusOK, resp.Status)
	require.Contains(t, string(resp.Body), "Finbot")
}

func TestHTTPLocaleGate(t *testing.T) {
	api := startAPI(t)
	me := api.do(t, http.MethodGet, "/v1/me", userA, "", nil)
	require.Equal(t, http.StatusOK, me.Status)
	var profile meBody
	require.NoError(t, json.Unmarshal(me.Body, &profile))
	require.False(t, domain.KnownLocale(profile.Locale))

	patched := api.do(t, http.MethodPatch, "/v1/me/locale", userA, "locale-1", map[string]any{
		"locale": "ru",
	})
	require.Equal(t, http.StatusOK, patched.Status)

	again := api.do(t, http.MethodGet, "/v1/me", userA, "", nil)
	require.Equal(t, http.StatusOK, again.Status)
	require.NoError(t, json.Unmarshal(again.Body, &profile))
	require.Equal(t, domain.LocaleRU, profile.Locale)

	stored, err := postgres.NewUserRepository(api.db).Get(t.Context(), userA)
	require.NoError(t, err)
	require.Equal(t, domain.LocaleRU, stored.Locale)
}

func TestHTTPFeedbackForwardsToAdmin(t *testing.T) {
	notify := mocks.NewMockNotifier(t)
	notify.EXPECT().Notify(mock.Anything, domain.UserID(99), "Feedback from 42 (@u42):\n\nplease add history").Return(nil)
	api := startAPI(t, apiStart{adminID: 99, notify: notify})
	resp := api.do(t, http.MethodPost, "/v1/feedback", userA, "fb-1", map[string]any{
		"body": "please add history",
	})
	require.Equal(t, http.StatusOK, resp.Status)
	require.JSONEq(t, `{"status":"sent"}`, string(resp.Body))
}

func TestHTTPFeedbackUnavailableWhenAdminUnset(t *testing.T) {
	api := startAPI(t)
	resp := api.do(t, http.MethodPost, "/v1/feedback", userA, "fb-off", map[string]any{
		"body": "hello",
	})
	require.Equal(t, http.StatusServiceUnavailable, resp.Status)
	require.Equal(t, "feedback_unavailable", decodeCodeBytes(t, resp.Body))
}

func TestHTTPUnauthenticatedIs401(t *testing.T) {
	api := startAPI(t)
	resp := api.do(t, http.MethodGet, "/v1/banks", 0, "", nil)
	require.Equal(t, http.StatusUnauthorized, resp.Status)
}

func TestHTTPTotalsMatchIncludedBanks(t *testing.T) {
	api := startAPI(t)

	empty := api.do(t, http.MethodGet, "/v1/totals", userA, "", nil)
	require.Equal(t, http.StatusOK, empty.Status)
	require.JSONEq(t, `{"totals":[{"currency":"USD","amount_cents":0}]}`, string(empty.Body))

	included := api.do(t, http.MethodPost, "/v1/banks", userA, "tot-in", map[string]any{
		"name":             "Holiday",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, included.Status)
	var travel bankBody
	require.NoError(t, json.Unmarshal(included.Body, &travel))

	addedUSD := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", travel.ID), userA, "tot-usd", map[string]any{
		"currency":     "USD",
		"amount_cents": 24000,
	})
	require.Equal(t, http.StatusOK, addedUSD.Status)
	addedUSDT := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", travel.ID), userA, "tot-usdt", map[string]any{
		"currency":     "USDT",
		"amount_cents": 60000,
	})
	require.Equal(t, http.StatusOK, addedUSDT.Status)

	excluded := api.do(t, http.MethodPost, "/v1/banks", userA, "tot-ex", map[string]any{
		"name":             "Gifts",
		"include_in_total": false,
		"currency":         "MDL",
	})
	require.Equal(t, http.StatusCreated, excluded.Status)
	var gifts bankBody
	require.NoError(t, json.Unmarshal(excluded.Body, &gifts))
	addedMDL := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", gifts.ID), userA, "tot-mdl", map[string]any{
		"currency":     "MDL",
		"amount_cents": 800,
	})
	require.Equal(t, http.StatusOK, addedMDL.Status)

	listed := api.do(t, http.MethodGet, "/v1/banks", userA, "", nil)
	require.Equal(t, http.StatusOK, listed.Status)
	var banks banksBody
	require.NoError(t, json.Unmarshal(listed.Body, &banks))
	require.Len(t, banks.Banks, 2)
	require.Equal(t, "Gifts", banks.Banks[0].Name)
	require.False(t, banks.Banks[0].IncludeInTotal)
	require.Equal(t, "Holiday", banks.Banks[1].Name)
	require.True(t, banks.Banks[1].IncludeInTotal)
	require.Len(t, banks.Banks[1].Balances, 2)
	require.Equal(t, domain.CurrencyUSD, banks.Banks[1].Balances[0].Currency)
	require.Equal(t, domain.Money(24000), banks.Banks[1].Balances[0].AmountCents)
	require.Equal(t, domain.CurrencyUSDT, banks.Banks[1].Balances[1].Currency)
	require.Equal(t, domain.Money(60000), banks.Banks[1].Balances[1].AmountCents)

	totals := api.do(t, http.MethodGet, "/v1/totals", userA, "", nil)
	require.Equal(t, http.StatusOK, totals.Status)
	var body totalsBody
	require.NoError(t, json.Unmarshal(totals.Body, &body))
	require.Equal(t, []totalBody{
		{Currency: domain.CurrencyUSD, AmountCents: 24000},
		{Currency: domain.CurrencyUSDT, AmountCents: 60000},
	}, body.Totals)

	hidden := api.do(t, http.MethodGet, "/v1/banks", userB, "", nil)
	require.Equal(t, http.StatusOK, hidden.Status)
	var other banksBody
	require.NoError(t, json.Unmarshal(hidden.Body, &other))
	require.Empty(t, other.Banks)
}

func TestHTTPCreateAddAndIsolation(t *testing.T) {
	api := startAPI(t)

	created := api.do(t, http.MethodPost, "/v1/banks", userA, "create-1", map[string]any{
		"name":             "Holiday",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))
	require.Equal(t, "Holiday", bank.Name)

	added := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "add-1", map[string]any{
		"currency":     "USD",
		"amount_cents": 1500,
	})
	require.Equal(t, http.StatusOK, added.Status)
	require.NoError(t, json.Unmarshal(added.Body, &bank))
	require.Equal(t, domain.Money(1500), bank.Balances[0].AmountCents)

	replay := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "add-1", map[string]any{
		"currency":     "USD",
		"amount_cents": 1500,
	})
	require.Equal(t, http.StatusOK, replay.Status)
	require.JSONEq(t, string(added.Body), string(replay.Body))

	listed := api.do(t, http.MethodGet, "/v1/banks", userA, "", nil)
	require.Equal(t, http.StatusOK, listed.Status)
	var banks banksBody
	require.NoError(t, json.Unmarshal(listed.Body, &banks))
	require.Len(t, banks.Banks, 1)
	require.Equal(t, domain.Money(1500), banks.Banks[0].Balances[0].AmountCents)

	hidden := api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userB, "", nil)
	require.Equal(t, http.StatusNotFound, hidden.Status)
	require.Equal(t, "bank_not_found", decodeCodeBytes(t, hidden.Body))

	spent := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/spend", bank.ID), userA, "spend-1", map[string]any{
		"currency":     "USD",
		"amount_cents": 500,
	})
	require.Equal(t, http.StatusOK, spent.Status)

	set := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/set", bank.ID), userA, "set-1", map[string]any{
		"currency":     "USD",
		"amount_cents": 2000,
	})
	require.Equal(t, http.StatusOK, set.Status)
	require.NoError(t, json.Unmarshal(set.Body, &bank))
	require.Equal(t, domain.Money(2000), bank.Balances[0].AmountCents)
}

func TestHTTPMoneyOpsMatchChat(t *testing.T) {
	api := startAPI(t)
	created := api.do(t, http.MethodPost, "/v1/banks", userA, "ops-create", map[string]any{
		"name":             "Holiday",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))

	added := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "ops-add-pln", map[string]any{
		"currency":     "PLN",
		"amount_cents": 1050,
	})
	require.Equal(t, http.StatusOK, added.Status)
	require.NoError(t, json.Unmarshal(added.Body, &bank))
	require.Equal(t, domain.Money(1050), amountOf(t, bank, "PLN"))
	require.Equal(t, domain.Money(0), amountOf(t, bank, "USD"))

	me := api.do(t, http.MethodGet, "/v1/me", userA, "", nil)
	require.Equal(t, http.StatusOK, me.Status)
	var profile meBody
	require.NoError(t, json.Unmarshal(me.Body, &profile))
	require.Equal(t, "PLN", profile.LastCurrency)

	missing := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/spend", bank.ID), userA, "ops-spend-missing", map[string]any{
		"currency":     "EUR",
		"amount_cents": 100,
	})
	require.Equal(t, http.StatusConflict, missing.Status)
	require.Equal(t, "currency_not_in_bank", decodeCodeBytes(t, missing.Body))

	got := api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "", nil)
	require.Equal(t, http.StatusOK, got.Status)
	require.NoError(t, json.Unmarshal(got.Body, &bank))
	require.Equal(t, domain.Money(1050), amountOf(t, bank, "PLN"))
	require.Len(t, bank.Balances, 2)

	negAdd := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "ops-neg-add", map[string]any{
		"currency":     "USD",
		"amount_cents": -1,
	})
	require.Equal(t, http.StatusBadRequest, negAdd.Status)
	require.Equal(t, "invalid_amount", decodeCodeBytes(t, negAdd.Body))

	zero := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "ops-zero", map[string]any{
		"currency":     "USD",
		"amount_cents": 0,
	})
	require.Equal(t, http.StatusOK, zero.Status)

	setNeg := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/set", bank.ID), userA, "ops-set-neg", map[string]any{
		"currency":     "USD",
		"amount_cents": -500,
	})
	require.Equal(t, http.StatusOK, setNeg.Status)
	require.NoError(t, json.Unmarshal(setNeg.Body, &bank))
	require.Equal(t, domain.Money(-500), amountOf(t, bank, "USD"))

	replay := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "ops-add-pln", map[string]any{
		"currency":     "PLN",
		"amount_cents": 1050,
	})
	require.Equal(t, http.StatusOK, replay.Status)
	got = api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "", nil)
	require.NoError(t, json.Unmarshal(got.Body, &bank))
	require.Equal(t, domain.Money(1050), amountOf(t, bank, "PLN"))
}

func TestHTTPRenameToggleDeleteAndDuplicateName(t *testing.T) {
	api := startAPI(t)
	created := api.do(t, http.MethodPost, "/v1/banks", userA, "crud-create", map[string]any{
		"name":             "Holiday",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))
	require.Equal(t, "Holiday", bank.Name)
	require.True(t, bank.IncludeInTotal)
	require.Len(t, bank.Balances, 1)
	require.Equal(t, domain.Money(0), bank.Balances[0].AmountCents)

	dup := api.do(t, http.MethodPost, "/v1/banks", userA, "crud-dup", map[string]any{
		"name":             "holiday",
		"include_in_total": false,
		"currency":         "EUR",
	})
	require.Equal(t, http.StatusConflict, dup.Status)
	require.Equal(t, "bank_name_taken", decodeCodeBytes(t, dup.Body))

	listed := api.do(t, http.MethodGet, "/v1/banks", userA, "", nil)
	require.Equal(t, http.StatusOK, listed.Status)
	var banks banksBody
	require.NoError(t, json.Unmarshal(listed.Body, &banks))
	require.Len(t, banks.Banks, 1)
	require.Equal(t, "Holiday", banks.Banks[0].Name)

	renamed := api.do(t, http.MethodPatch, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "crud-rename", map[string]any{
		"name": "HOLIDAY",
	})
	require.Equal(t, http.StatusOK, renamed.Status)
	require.NoError(t, json.Unmarshal(renamed.Body, &bank))
	require.Equal(t, "HOLIDAY", bank.Name)

	toggled := api.do(t, http.MethodPatch, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "crud-toggle", map[string]any{
		"include_in_total": false,
	})
	require.Equal(t, http.StatusOK, toggled.Status)
	require.NoError(t, json.Unmarshal(toggled.Body, &bank))
	require.False(t, bank.IncludeInTotal)

	deleted := api.do(t, http.MethodDelete, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "crud-delete", nil)
	require.Equal(t, http.StatusNoContent, deleted.Status)

	gone := api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "", nil)
	require.Equal(t, http.StatusNotFound, gone.Status)
}

func TestHTTPTransferQuoteMovedWritesNothing(t *testing.T) {
	api := startAPI(t)
	api.seedRates(t, map[string]string{"USD": "1", "UAH": "40"})

	created := api.do(t, http.MethodPost, "/v1/banks", userA, "fx-bank", map[string]any{
		"name":             "Holiday",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))

	added := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "fx-add", map[string]any{
		"currency":     "USD",
		"amount_cents": 10000,
	})
	require.Equal(t, http.StatusOK, added.Status)

	quote := api.do(t, http.MethodPost, "/v1/transfers/quote", userA, "", map[string]any{
		"from_bank_id":  bank.ID,
		"from_currency": "USD",
		"to_bank_id":    bank.ID,
		"to_currency":   "UAH",
		"amount_cents":  1000,
	})
	require.Equal(t, http.StatusOK, quote.Status)
	var quoted quoteBody
	require.NoError(t, json.Unmarshal(quote.Body, &quoted))
	require.Equal(t, domain.Money(40000), quoted.DestCents)

	api.seedRates(t, map[string]string{"USD": "1", "UAH": "41"})

	moved := api.do(t, http.MethodPost, "/v1/transfers", userA, "fx-confirm", map[string]any{
		"from_bank_id":         bank.ID,
		"from_currency":        "USD",
		"to_bank_id":           bank.ID,
		"to_currency":          "UAH",
		"amount_cents":         1000,
		"confirmed_dest_cents": quoted.DestCents,
	})
	require.Equal(t, http.StatusConflict, moved.Status)
	require.Equal(t, "quote_moved", decodeCodeBytes(t, moved.Body))

	got := api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "", nil)
	require.Equal(t, http.StatusOK, got.Status)
	require.NoError(t, json.Unmarshal(got.Body, &bank))
	require.Len(t, bank.Balances, 1)
	require.Equal(t, domain.CurrencyUSD, bank.Balances[0].Currency)
	require.Equal(t, domain.Money(10000), bank.Balances[0].AmountCents)
}

func TestHTTPMutatingBodyOverMaxBytesIsInvalidRequest(t *testing.T) {
	api := startAPI(t)
	bank := createBankHTTP(t, api, "big-bank", "Holiday")
	reqBody := bytes.Repeat([]byte("a"), maxBodyBytes+1)
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "tma "+signInitData(t, testBotToken, time.Now().UTC(), `{"id":42,"username":"u42"}`))
	req.Header.Set("Idempotency-Key", "big-add")
	rec := httptest.NewRecorder()
	api.handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "invalid_request", decodeCodeBytes(t, rec.Body.Bytes()))
}

func TestHTTPAutomationIsolation(t *testing.T) {
	api := startAPI(t)
	created := api.do(t, http.MethodPost, "/v1/banks", userA, "iso-bank", map[string]any{
		"name":             "Live",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))

	auto := api.do(t, http.MethodPost, "/v1/automations", userA, "iso-auto", map[string]any{
		"name": "Salary",
		"steps": []map[string]any{{
			"kind":         "add",
			"bank_id":      bank.ID,
			"currency":     "USD",
			"amount_cents": 2500,
		}},
	})
	require.Equal(t, http.StatusCreated, auto.Status)
	var automation automationBody
	require.NoError(t, json.Unmarshal(auto.Body, &automation))

	got := api.do(t, http.MethodGet, fmt.Sprintf("/v1/automations/%d", automation.ID), userB, "", nil)
	require.Equal(t, http.StatusNotFound, got.Status)
	require.Equal(t, "automation_not_found", decodeCodeBytes(t, got.Body))

	ran := api.do(t, http.MethodPost, fmt.Sprintf("/v1/automations/%d/run", automation.ID), userB, "iso-run", nil)
	require.Equal(t, http.StatusNotFound, ran.Status)
	require.Equal(t, "automation_not_found", decodeCodeBytes(t, ran.Body))

	deleted := api.do(t, http.MethodDelete, fmt.Sprintf("/v1/automations/%d", automation.ID), userB, "iso-del", nil)
	require.Equal(t, http.StatusNotFound, deleted.Status)
	require.Equal(t, "automation_not_found", decodeCodeBytes(t, deleted.Body))

	still := api.do(t, http.MethodGet, fmt.Sprintf("/v1/automations/%d", automation.ID), userA, "", nil)
	require.Equal(t, http.StatusOK, still.Status)
}

func TestHTTPQuoteMissingSourceCurrency(t *testing.T) {
	api := startAPI(t)
	from := createBankHTTP(t, api, "quote-from", "From")
	to := createBankHTTP(t, api, "quote-to", "To")
	quote := api.do(t, http.MethodPost, "/v1/transfers/quote", userA, "", map[string]any{
		"from_bank_id":  from.ID,
		"from_currency": "EUR",
		"to_bank_id":    to.ID,
		"to_currency":   "EUR",
		"amount_cents":  100,
	})
	require.Equal(t, http.StatusConflict, quote.Status)
	require.Equal(t, "currency_not_in_bank", decodeCodeBytes(t, quote.Body))
}

func TestHTTPPatchBankNameAndIncludeTogether(t *testing.T) {
	api := startAPI(t)
	bank := createBankHTTP(t, api, "patch-both", "Holiday")
	patched := api.do(t, http.MethodPatch, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "patch-both-1", map[string]any{
		"name":             "Trips",
		"include_in_total": false,
	})
	require.Equal(t, http.StatusOK, patched.Status)
	require.NoError(t, json.Unmarshal(patched.Body, &bank))
	require.Equal(t, "Trips", bank.Name)
	require.False(t, bank.IncludeInTotal)
}

func TestHTTPIdempotencyKeyConflictOnDifferentBody(t *testing.T) {
	api := startAPI(t)
	bank := createBankHTTP(t, api, "idem-bank", "Holiday")
	added := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "idem-same", map[string]any{
		"currency":     "USD",
		"amount_cents": 100,
	})
	require.Equal(t, http.StatusOK, added.Status)

	conflict := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "idem-same", map[string]any{
		"currency":     "USD",
		"amount_cents": 200,
	})
	require.Equal(t, http.StatusConflict, conflict.Status)
	require.Equal(t, "idempotency_key_conflict", decodeCodeBytes(t, conflict.Body))

	got := api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "", nil)
	require.NoError(t, json.Unmarshal(got.Body, &bank))
	require.Equal(t, domain.Money(100), bank.Balances[0].AmountCents)
}

func TestHTTPCreateBankAcceptsParseISOCurrency(t *testing.T) {
	api := startAPI(t)
	created := api.do(t, http.MethodPost, "/v1/banks", userA, "iso-xxx", map[string]any{
		"name":             "ISO",
		"include_in_total": true,
		"currency":         "XXX",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))
	require.Equal(t, "XXX", bank.Balances[0].Currency)
}

func TestHTTPAutomationRun(t *testing.T) {
	api := startAPI(t)
	created := api.do(t, http.MethodPost, "/v1/banks", userA, "auto-bank", map[string]any{
		"name":             "Live",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))

	auto := api.do(t, http.MethodPost, "/v1/automations", userA, "auto-create", map[string]any{
		"name": "Salary",
		"steps": []map[string]any{{
			"kind":         "add",
			"bank_id":      bank.ID,
			"currency":     "USD",
			"amount_cents": 2500,
		}},
	})
	require.Equal(t, http.StatusCreated, auto.Status)
	var automation automationBody
	require.NoError(t, json.Unmarshal(auto.Body, &automation))

	ran := api.do(t, http.MethodPost, fmt.Sprintf("/v1/automations/%d/run", automation.ID), userA, "auto-run", nil)
	require.Equal(t, http.StatusOK, ran.Status)

	got := api.do(t, http.MethodGet, fmt.Sprintf("/v1/banks/%d", bank.ID), userA, "", nil)
	require.NoError(t, json.Unmarshal(got.Body, &bank))
	require.Equal(t, domain.Money(2500), bank.Balances[0].AmountCents)
}

func TestHTTPSameCurrencyTransfer(t *testing.T) {
	api := startAPI(t)
	from := createBankHTTP(t, api, "from-bank", "From")
	to := createBankHTTP(t, api, "to-bank", "To")
	added := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", from.ID), userA, "xfer-add", map[string]any{
		"currency":     "USD",
		"amount_cents": 800,
	})
	require.Equal(t, http.StatusOK, added.Status)

	moved := api.do(t, http.MethodPost, "/v1/transfers", userA, "xfer-1", map[string]any{
		"from_bank_id":  from.ID,
		"from_currency": "USD",
		"to_bank_id":    to.ID,
		"to_currency":   "USD",
		"amount_cents":  300,
	})
	require.Equal(t, http.StatusOK, moved.Status)
	var result transferResultBody
	require.NoError(t, json.Unmarshal(moved.Body, &result))
	require.Equal(t, domain.Money(500), result.From.Balances[0].AmountCents)
	require.Equal(t, domain.Money(300), result.To.Balances[0].AmountCents)
}

func TestHTTPMiniAppCallUpdatesActivity(t *testing.T) {
	api := startAPI(t)
	me := api.do(t, http.MethodGet, "/v1/me", userA, "", nil)
	require.Equal(t, http.StatusOK, me.Status)

	stale := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	warned := stale.Add(time.Hour)
	_, err := api.db.ExecContext(t.Context(), `
		UPDATE users
		SET last_activity_at = $1, inactivity_warned_at = $2
		WHERE telegram_id = $3`, stale, warned, userA)
	require.NoError(t, err)

	listed := api.do(t, http.MethodGet, "/v1/banks", userA, "", nil)
	require.Equal(t, http.StatusOK, listed.Status)

	stored, err := postgres.NewUserRepository(api.db).Get(t.Context(), userA)
	require.NoError(t, err)
	require.True(t, stored.LastActivityAt.After(stale))
	require.Nil(t, stored.InactivityWarnedAt)
}

type apiHarness struct {
	handler http.Handler
	cache   *rediscache.Cache
	db      *sql.DB
	svc     *service.Service
}

type apiResponse struct {
	Status int
	Body   []byte
}

type apiStart struct {
	adminID domain.UserID
	notify  Notifier
}

func startAPI(t *testing.T, extra ...apiStart) *apiHarness {
	t.Helper()
	var opts apiStart
	if len(extra) > 0 {
		opts = extra[0]
	}
	ctx := context.Background()
	db, err := postgres.Open(ctx, postgresURL())
	if err != nil {
		t.Fatalf("open postgres: %v (start local Postgres with docker compose up -d)", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close postgres: %v", err)
		}
	})
	if _, err := db.ExecContext(ctx, `TRUNCATE users RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	prefix := fmt.Sprintf(
		"finbot:http:%s:%d:",
		strings.ReplaceAll(t.Name(), "/", "_"),
		time.Now().UnixNano(),
	)
	cache, err := rediscache.Open(ctx, redisURL(), prefix)
	if err != nil {
		t.Fatalf("open redis: %v (start local Redis with docker compose up -d)", err)
	}
	t.Cleanup(func() {
		if err := cache.Close(); err != nil {
			t.Errorf("close redis: %v", err)
		}
	})

	rates, err := fx.New(fx.Config{FreshTTL: "1h", CacheTTL: "24h", HTTPTimeout: "3s"}, cache, http.DefaultClient)
	require.NoError(t, err)
	svc := service.New(
		postgres.NewBankRepository(db),
		postgres.NewAutomationRepository(db),
		postgres.NewUserRepository(db),
		postgres.NewOperationRepository(db),
		postgres.NewTransactor(db),
		clock.New(),
		service.Config{
			Trial:   service.TrialConfig{Duration: "168h"},
			Default: service.DefaultConfig{Currency: "USD"},
		},
		rates,
	)
	api, err := New(Options{
		Token:          testBotToken,
		AuthTTL:        24 * time.Hour,
		IdempotencyTTL: time.Hour,
		AdminID:        opts.adminID,
		Service:        svc,
		Cache:          cache,
		Clock:          clock.New(),
		Notifier:       opts.notify,
	})
	require.NoError(t, err)
	return &apiHarness{handler: api.Handler(), cache: cache, db: db, svc: svc}
}

func (a *apiHarness) seedRates(t *testing.T, rates map[string]string) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"fetched_at": time.Now().UTC().Format(time.RFC3339),
		"rates":      rates,
	})
	require.NoError(t, err)
	require.NoError(t, a.cache.Set(context.Background(), "fx:usd", raw, 24*time.Hour))
}

func (a *apiHarness) do(
	t *testing.T,
	method, path string,
	userID domain.UserID,
	idem string,
	payload any,
) apiResponse {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		require.NoError(t, err)
		body = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if userID != 0 {
		userJSON := fmt.Sprintf(`{"id":%d,"username":"u%d"}`, userID, userID)
		req.Header.Set("Authorization", "tma "+signInitData(t, testBotToken, time.Now().UTC(), userJSON))
	}
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return apiResponse{Status: rec.Code, Body: rec.Body.Bytes()}
}

func createBankHTTP(t *testing.T, api *apiHarness, idem, name string) bankBody {
	t.Helper()
	created := api.do(t, http.MethodPost, "/v1/banks", userA, idem, map[string]any{
		"name":             name,
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))
	return bank
}

func amountOf(t *testing.T, bank bankBody, currency string) domain.Money {
	t.Helper()
	for _, row := range bank.Balances {
		if row.Currency == currency {
			return row.AmountCents
		}
	}
	t.Fatalf("missing %s on %s", currency, bank.Name)
	return 0
}

func decodeCodeBytes(t *testing.T, body []byte) string {
	t.Helper()
	var payload struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(body, &payload))
	return payload.Code
}

func postgresURL() string {
	if u := strings.TrimSpace(os.Getenv("POSTGRES_TEST_URL")); u != "" {
		return u
	}
	return defaultPostgresURL
}

func redisURL() string {
	if u := strings.TrimSpace(os.Getenv("REDIS_TEST_URL")); u != "" {
		return u
	}
	return defaultRedisURL
}
