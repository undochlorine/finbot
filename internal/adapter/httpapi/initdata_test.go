package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
)

const testBotToken = "123456:TESTTOKEN"

func TestValidateInitData(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	ttl := 24 * time.Hour
	userJSON := `{"id":42,"username":"alice"}`

	t.Run("accepts a fresh signed payload", func(t *testing.T) {
		raw := signInitData(t, testBotToken, now, userJSON)
		got, err := validateInitData(raw, testBotToken, now, ttl)
		require.NoError(t, err)
		require.Equal(t, initUser{ID: 42, Username: "alice"}, got)
	})

	t.Run("rejects a bad hash", func(t *testing.T) {
		raw := signInitData(t, testBotToken, now, userJSON)
		values, err := url.ParseQuery(raw)
		require.NoError(t, err)
		values.Set("hash", "00"+values.Get("hash")[2:])
		_, err = validateInitData(values.Encode(), testBotToken, now, ttl)
		require.Error(t, err)
	})

	t.Run("rejects expired auth_date", func(t *testing.T) {
		raw := signInitData(t, testBotToken, now.Add(-25*time.Hour), userJSON)
		_, err := validateInitData(raw, testBotToken, now, ttl)
		require.Error(t, err)
	})

	t.Run("rejects missing user", func(t *testing.T) {
		raw := signInitData(t, testBotToken, now, "")
		_, err := validateInitData(raw, testBotToken, now, ttl)
		require.Error(t, err)
	})
}

func signInitData(t *testing.T, token string, authDate time.Time, userJSON string) string {
	t.Helper()
	values := url.Values{}
	values.Set("auth_date", strconv.FormatInt(authDate.Unix(), 10))
	values.Set("query_id", "AAE")
	if userJSON != "" {
		values.Set("user", userJSON)
	}
	mac := hmac.New(sha256.New, []byte("WebAppData"))
	_, err := mac.Write([]byte(token))
	require.NoError(t, err)
	secret := mac.Sum(nil)

	check := "auth_date=" + values.Get("auth_date") + "\nquery_id=" + values.Get("query_id")
	if userJSON != "" {
		check += "\nuser=" + userJSON
	}
	sig := hmac.New(sha256.New, secret)
	_, err = sig.Write([]byte(check))
	require.NoError(t, err)
	values.Set("hash", hex.EncodeToString(sig.Sum(nil)))
	return values.Encode()
}

func TestValidateInitDataUserIDType(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	raw := signInitData(t, testBotToken, now, `{"id":42}`)
	got, err := validateInitData(raw, testBotToken, now, time.Hour)
	require.NoError(t, err)
	require.Equal(t, domain.UserID(42), got.ID)
	require.Empty(t, got.Username)
}
