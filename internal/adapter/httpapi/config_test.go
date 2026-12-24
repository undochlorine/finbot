package httpapi

import (
	"context"
	"testing"
)

func TestListenConfigBindAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		port string
		want string
	}{
		{name: "default", addr: ":8080", want: ":8080"},
		{name: "http addr", addr: "127.0.0.1:9090", want: "127.0.0.1:9090"},
		{name: "railway port wins", addr: ":8080", port: "3000", want: ":3000"},
		{name: "railway port already colon", addr: ":8080", port: ":3000", want: ":3000"},
		{name: "blank port keeps http addr", addr: ":8080", port: "  ", want: ":8080"},
		{name: "empty addr", want: ":8080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ListenConfig{Addr: tt.addr}.BindAddr(tt.port)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPublicConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{name: "blank", url: "  "},
		{name: "https origin", url: "https://finbot-staging.up.railway.app", want: "https://finbot-staging.up.railway.app"},
		{name: "trims slash", url: "https://finbot-staging.up.railway.app/", want: "https://finbot-staging.up.railway.app"},
		{name: "http local", url: "http://127.0.0.1:8080", want: "http://127.0.0.1:8080"},
		{name: "missing scheme", url: "finbot-staging.up.railway.app", wantErr: true},
		{name: "path rejected", url: "https://finbot-staging.up.railway.app/app", wantErr: true},
		{name: "query rejected", url: "https://finbot-staging.up.railway.app?x=1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := PublicConfig{URL: tt.url}
			err := cfg.ValidateWithContext(context.Background())
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.URL != tt.want {
				t.Fatalf("got %q, want %q", cfg.URL, tt.want)
			}
		})
	}
}
