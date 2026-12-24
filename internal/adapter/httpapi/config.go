package httpapi

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type AuthConfig struct {
	AuthTTL        string `env:"AUTH_TTL" envDefault:"24h"`
	IdempotencyTTL string `env:"IDEMPOTENCY_TTL" envDefault:"24h"`
}

type ListenConfig struct {
	Addr string `env:"ADDR" envDefault:":8080"`
}

type PublicConfig struct {
	URL string `env:"PUBLIC_URL"`
}

func (c *AuthConfig) ValidateWithContext(ctx context.Context) error {
	c.AuthTTL = strings.TrimSpace(c.AuthTTL)
	c.IdempotencyTTL = strings.TrimSpace(c.IdempotencyTTL)
	return validation.ValidateStructWithContext(ctx, c,
		validation.Field(&c.AuthTTL, validation.By(parsePositiveDuration("WEBAPP_AUTH_TTL"))),
		validation.Field(&c.IdempotencyTTL, validation.By(parsePositiveDuration("WEBAPP_IDEMPOTENCY_TTL"))),
	)
}

func (c *ListenConfig) ValidateWithContext(ctx context.Context) error {
	c.Addr = strings.TrimSpace(c.Addr)
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	return validation.ValidateStructWithContext(ctx, c,
		validation.Field(&c.Addr, validation.Required.Error("HTTP_ADDR is required")),
	)
}

func (c ListenConfig) BindAddr(port string) string {
	if p := strings.TrimSpace(port); p != "" {
		return ":" + strings.TrimPrefix(p, ":")
	}
	if addr := strings.TrimSpace(c.Addr); addr != "" {
		return addr
	}
	return ":8080"
}

func (c *PublicConfig) ValidateWithContext(ctx context.Context) error {
	c.URL = strings.TrimRight(strings.TrimSpace(c.URL), "/")
	if c.URL == "" {
		return nil
	}
	return validation.ValidateStructWithContext(ctx, c,
		validation.Field(&c.URL, validation.By(requirePublicOrigin)),
	)
}

func requirePublicOrigin(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("WEB_PUBLIC_URL is invalid")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("WEB_PUBLIC_URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("WEB_PUBLIC_URL must be an http or https origin")
	}
	if parsed.Host == "" {
		return fmt.Errorf("WEB_PUBLIC_URL must include a host")
	}
	if parsed.User != nil {
		return fmt.Errorf("WEB_PUBLIC_URL must not include user info")
	}
	if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("WEB_PUBLIC_URL must be an origin without a path")
	}
	return nil
}

func (c AuthConfig) ParsedAuthTTL() (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(c.AuthTTL))
	if err != nil {
		return 0, fmt.Errorf("WEBAPP_AUTH_TTL: %w", err)
	}
	return d, nil
}

func (c AuthConfig) ParsedIdempotencyTTL() (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(c.IdempotencyTTL))
	if err != nil {
		return 0, fmt.Errorf("WEBAPP_IDEMPOTENCY_TTL: %w", err)
	}
	return d, nil
}

func parsePositiveDuration(name string) validation.RuleFunc {
	return func(value any) error {
		raw, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s is invalid", name)
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return fmt.Errorf("%s is required", name)
		}
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if parsed <= 0 {
			return fmt.Errorf("%s must be > 0", name)
		}
		return nil
	}
}
