package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"finbot/internal/domain"
)

type initUser struct {
	ID       domain.UserID
	Username string
}

type initUserJSON struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func validateInitData(raw, token string, now time.Time, ttl time.Duration) (initUser, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return initUser{}, fmt.Errorf("init data: empty")
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return initUser{}, fmt.Errorf("init data: %w", err)
	}
	gotHash := strings.TrimSpace(values.Get("hash"))
	if gotHash == "" {
		return initUser{}, fmt.Errorf("init data: missing hash")
	}
	values.Del("hash")

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values.Get(key))
	}
	check := strings.Join(parts, "\n")

	mac := hmac.New(sha256.New, []byte("WebAppData"))
	if _, err := mac.Write([]byte(token)); err != nil {
		return initUser{}, fmt.Errorf("init data: secret: %w", err)
	}
	sig := hmac.New(sha256.New, mac.Sum(nil))
	if _, err := sig.Write([]byte(check)); err != nil {
		return initUser{}, fmt.Errorf("init data: hash: %w", err)
	}
	want := sig.Sum(nil)
	got, err := hex.DecodeString(gotHash)
	if err != nil {
		return initUser{}, fmt.Errorf("init data: hash: %w", err)
	}
	if subtle.ConstantTimeCompare(want, got) != 1 {
		return initUser{}, fmt.Errorf("init data: bad hash")
	}

	authUnix, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return initUser{}, fmt.Errorf("init data: auth_date: %w", err)
	}
	authAt := time.Unix(authUnix, 0).UTC()
	if now.UTC().Sub(authAt) > ttl || authAt.After(now.UTC().Add(time.Minute)) {
		return initUser{}, fmt.Errorf("init data: stale auth_date")
	}

	userRaw := values.Get("user")
	if userRaw == "" {
		return initUser{}, fmt.Errorf("init data: missing user")
	}
	var parsed initUserJSON
	if err := json.Unmarshal([]byte(userRaw), &parsed); err != nil {
		return initUser{}, fmt.Errorf("init data: user: %w", err)
	}
	if parsed.ID == 0 {
		return initUser{}, fmt.Errorf("init data: missing user id")
	}
	return initUser{ID: domain.UserID(parsed.ID), Username: parsed.Username}, nil
}
