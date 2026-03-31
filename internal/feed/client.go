package feed

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/RumenDamyanov/nginx-waf-feeds/internal/config"
)

// Client fetches and parses IP feeds.
type Client struct {
	http   *http.Client
	logger *slog.Logger
}

// NewClient creates a feed client with sensible defaults.
func NewClient(logger *slog.Logger) *Client {
	return &Client{
		http: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     60 * time.Second,
				DisableCompression:  false,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
		logger: logger,
	}
}

// Fetch downloads a feed and returns parsed IP/CIDR entries.
func (c *Client) Fetch(ctx context.Context, f config.FeedConfig) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "nginx-waf-feeds/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", f.URL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: status %d", f.URL, resp.StatusCode)
	}

	// Limit response body to 50MB
	limited := io.LimitReader(resp.Body, 50*1024*1024)

	parser := selectParser(f.Parser)
	return parser(limited)
}

type parserFunc func(r io.Reader) ([]string, error)

func selectParser(name string) parserFunc {
	switch strings.ToLower(name) {
	case "spamhaus":
		return parseSpamhaus
	default:
		return parsePlain
	}
}

// parsePlain handles plain text lists with one IP/CIDR per line.
func parsePlain(r io.Reader) ([]string, error) {
	var ips []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if ip := validateIP(line); ip != "" {
			ips = append(ips, ip)
		}
	}
	return ips, scanner.Err()
}

// parseSpamhaus handles Spamhaus DROP format: "CIDR ; SBLxxxxxx"
func parseSpamhaus(r io.Reader) ([]string, error) {
	var ips []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		// Format: "x.x.x.x/xx ; SBLxxxxxx"
		parts := strings.SplitN(line, ";", 2)
		entry := strings.TrimSpace(parts[0])
		if ip := validateIP(entry); ip != "" {
			ips = append(ips, ip)
		}
	}
	return ips, scanner.Err()
}

// validateIP checks if a string is a valid IP address or CIDR.
func validateIP(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	// Try CIDR first
	if strings.Contains(s, "/") {
		_, _, err := net.ParseCIDR(s)
		if err != nil {
			return ""
		}
		return s
	}

	// Try plain IP
	if ip := net.ParseIP(s); ip != nil {
		return s
	}

	return ""
}
