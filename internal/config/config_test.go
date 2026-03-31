package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")

	content := `
general:
  lists_dir: /tmp/test-lists
  log_level: info

feeds:
  - name: test-feed
    url: https://example.com/ips.txt
    output: test.txt
    schedule: "*/30 * * * *"
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.General.ListsDir != "/tmp/test-lists" {
		t.Errorf("lists_dir = %q, want /tmp/test-lists", cfg.General.ListsDir)
	}
	if len(cfg.Feeds) != 1 {
		t.Fatalf("feeds count = %d, want 1", len(cfg.Feeds))
	}
	if cfg.Feeds[0].Name != "test-feed" {
		t.Errorf("feed name = %q, want test-feed", cfg.Feeds[0].Name)
	}
}

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")

	content := `
feeds:
  - name: f1
    url: https://example.com/list.txt
    output: out.txt
    schedule: "0 * * * *"
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.General.ListsDir != "/etc/nginx/waf-lists" {
		t.Errorf("default lists_dir = %q", cfg.General.ListsDir)
	}
	if cfg.General.LogLevel != "info" {
		t.Errorf("default log_level = %q", cfg.General.LogLevel)
	}
}

func TestValidateNoFeeds(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")
	content := `
general:
  lists_dir: /tmp/test
feeds: []
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgFile)
	if err == nil {
		t.Fatal("expected error for empty feeds")
	}
}

func TestValidateDuplicateName(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")
	content := `
feeds:
  - name: dup
    url: https://example.com/a.txt
    output: a.txt
    schedule: "0 * * * *"
  - name: dup
    url: https://example.com/b.txt
    output: b.txt
    schedule: "0 * * * *"
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgFile)
	if err == nil {
		t.Fatal("expected error for duplicate feed name")
	}
}

func TestValidateBadURL(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")
	content := `
feeds:
  - name: bad
    url: ftp://example.com/list.txt
    output: out.txt
    schedule: "0 * * * *"
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgFile)
	if err == nil {
		t.Fatal("expected error for non-http URL")
	}
}

func TestEnvExpansion(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")

	t.Setenv("TEST_LISTS_DIR", "/custom/path")

	content := `
general:
  lists_dir: ${TEST_LISTS_DIR}

feeds:
  - name: f1
    url: https://example.com/list.txt
    output: out.txt
    schedule: "0 * * * *"
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.General.ListsDir != "/custom/path" {
		t.Errorf("env expansion: lists_dir = %q, want /custom/path", cfg.General.ListsDir)
	}
}
