package feed

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RumenDamyanov/nginx-waf-feeds/internal/config"
)

func testLogger() *slog.Logger {
	return slog.Default()
}

func TestFetchPlain(t *testing.T) {
	body := "# comment\n192.168.1.1\n10.0.0.0/8\n\n2001:db8::1\nbadentry\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	defer srv.Close()

	client := NewClient(testLogger())
	f := config.FeedConfig{Name: "test", URL: srv.URL, Parser: "plain"}
	ips, err := client.Fetch(context.Background(), f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 3 {
		t.Fatalf("got %d IPs, want 3: %v", len(ips), ips)
	}
}

func TestFetchSpamhaus(t *testing.T) {
	body := "; Spamhaus DROP\n1.2.3.0/24 ; SBL000001\n5.6.7.0/16 ; SBL000002\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	defer srv.Close()

	client := NewClient(testLogger())
	f := config.FeedConfig{Name: "test", URL: srv.URL, Parser: "spamhaus"}
	ips, err := client.Fetch(context.Background(), f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 2 {
		t.Fatalf("got %d IPs, want 2: %v", len(ips), ips)
	}
}

func TestFetchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewClient(testLogger())
	f := config.FeedConfig{Name: "test", URL: srv.URL}
	_, err := client.Fetch(context.Background(), f)
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}

func TestValidateIP(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"192.168.1.1", "192.168.1.1"},
		{"10.0.0.0/8", "10.0.0.0/8"},
		{"2001:db8::1", "2001:db8::1"},
		{"fe80::/10", "fe80::/10"},
		{"not-an-ip", ""},
		{"", ""},
		{"256.1.1.1", ""},
	}
	for _, tt := range tests {
		got := validateIP(tt.input)
		if got != tt.want {
			t.Errorf("validateIP(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
