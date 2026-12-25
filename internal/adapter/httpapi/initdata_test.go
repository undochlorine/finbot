package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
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

	tests := []struct {
		name    string
		raw     func(t *testing.T) string
		want    initUser
		wantErr bool
	}{
		{
			name: "accepts a fresh signed payload",
			raw: func(t *testing.T) string {
				return signInitData(t, testBotToken, now, userJSON)
			},
			want: initUser{ID: 42, Username: "alice"},
		},
		{
			name: "rejects a bad hash",
			raw: func(t *testing.T) string {
				raw := signInitData(t, testBotToken, now, userJSON)
				values, err := url.ParseQuery(raw)
				require.NoError(t, err)
				values.Set("hash", "00"+values.Get("hash")[2:])
				return values.Encode()
			},
			wantErr: true,
		},
		{
			name: "rejects expired auth_date",
			raw: func(t *testing.T) string {
				return signInitData(t, testBotToken, now.Add(-25*time.Hour), userJSON)
			},
			wantErr: true,
		},
		{
			name: "rejects missing user",
			raw: func(t *testing.T) string {
				return signInitData(t, testBotToken, now, "")
			},
			wantErr: true,
		},
		{
			name: "accepts auth_date one minute ahead",
			raw: func(t *testing.T) string {
				return signInitData(t, testBotToken, now.Add(time.Minute), userJSON)
			},
			want: initUser{ID: 42, Username: "alice"},
		},
		{
			name: "rejects auth_date two minutes ahead",
			raw: func(t *testing.T) string {
				return signInitData(t, testBotToken, now.Add(2*time.Minute), userJSON)
			},
			wantErr: true,
		},
		{
			name: "accepts a signed payload that includes signature",
			raw: func(t *testing.T) string {
				return signInitDataFields(t, testBotToken, now, userJSON, map[string]string{
					"signature": "telegram-ed25519-signature",
				})
			},
			want: initUser{ID: 42, Username: "alice"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateInitData(tt.raw(t), testBotToken, now, ttl)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func signInitData(t *testing.T, token string, authDate time.Time, userJSON string) string {
	t.Helper()
	return signInitDataFields(t, token, authDate, userJSON, nil)
}

func signInitDataFields(t *testing.T, token string, authDate time.Time, userJSON string, extra map[string]string) string {
	t.Helper()
	values := url.Values{}
	values.Set("auth_date", strconv.FormatInt(authDate.Unix(), 10))
	values.Set("query_id", "AAE")
	if userJSON != "" {
		values.Set("user", userJSON)
	}
	for key, value := range extra {
		values.Set(key, value)
	}
	mac := hmac.New(sha256.New, []byte("WebAppData"))
	_, err := mac.Write([]byte(token))
	require.NoError(t, err)
	secret := mac.Sum(nil)

	checkValues := url.Values{}
	for key, vals := range values {
		checkValues[key] = vals
	}
	keys := make([]string, 0, len(checkValues))
	for key := range checkValues {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+checkValues.Get(key))
	}
	check := strings.Join(parts, "\n")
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
