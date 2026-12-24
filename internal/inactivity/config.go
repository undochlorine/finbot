package inactivity

import (
	"context"
	"fmt"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Config struct {
	TTL      string `env:"TTL" envDefault:"2880h"`
	Interval string `env:"INTERVAL" envDefault:"168h"`
}

func (c *Config) ValidateWithContext(ctx context.Context) error {
	c.TTL = strings.TrimSpace(c.TTL)
	c.Interval = strings.TrimSpace(c.Interval)
	return validation.ValidateStructWithContext(ctx, c,
		validation.Field(&c.TTL, validation.By(parsePositiveDuration("INACTIVITY_TTL"))),
		validation.Field(&c.Interval, validation.By(parsePositiveDuration("INACTIVITY_INTERVAL"))),
	)
}

func (c Config) Parsed() (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(c.TTL))
	if err != nil {
		return 0, fmt.Errorf("INACTIVITY_TTL: %w", err)
	}
	return d, nil
}

func (c Config) ParsedInterval() (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(c.Interval))
	if err != nil {
		return 0, fmt.Errorf("INACTIVITY_INTERVAL: %w", err)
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
