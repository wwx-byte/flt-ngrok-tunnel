package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tunnel.json")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("NGROK_AUTHTOKEN", "")
	path := configFile(t, `{"authtoken":" test-token ","url":" https://example.ngrok-free.app "}`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Authtoken != "test-token" || cfg.URL != "https://example.ngrok-free.app" || cfg.Upstream != "http://127.0.0.1:8766" {
		t.Fatalf("unexpected config: %#v", cfg)
	}
	t.Setenv("NGROK_AUTHTOKEN", "environment-token")
	cfg, err = loadConfig(path)
	if err != nil || cfg.Authtoken != "environment-token" {
		t.Fatalf("environment override failed: %v", err)
	}
}

func TestRejectInvalidConfig(t *testing.T) {
	t.Setenv("NGROK_AUTHTOKEN", "")
	cases := map[string]string{
		"malformed":        `{"authtoken":"synthetic-secret",`,
		"unknown":          `{"authtoken":"synthetic-secret","unknown":true}`,
		"trailing":         `{} {}`,
		"trailing garbage": `{} invalid`,
		"missing token":    `{"url":"https://example.ngrok-free.app"}`,
		"missing url":      `{"authtoken":"synthetic-secret"}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadConfig(configFile(t, content))
			if err == nil {
				t.Fatal("expected failure")
			}
			if strings.Contains(err.Error(), "synthetic-secret") {
				t.Fatal("error exposed token")
			}
		})
	}
	if _, err := loadConfig(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing config must fail")
	}
}

func TestRejectInvalidOrigins(t *testing.T) {
	t.Setenv("NGROK_AUTHTOKEN", "")
	for _, field := range []string{"url", "upstream"} {
		for _, value := range []string{"", "example.com", "ftp://example.com", "https://u:p@example.com", "https://example.com/path", "https://example.com?x=1", "https://example.com?", "https://example.com#fragment", "https://example.com:bad"} {
			if field == "upstream" && value == "" {
				continue
			}
			t.Run(field+"/"+value, func(t *testing.T) {
				raw := map[string]string{"authtoken": "synthetic-secret", "url": "https://example.ngrok-free.app", "upstream": "http://127.0.0.1:8766"}
				raw[field] = value
				content, err := json.Marshal(raw)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := loadConfig(configFile(t, string(content))); err == nil {
					t.Fatal("invalid origin accepted")
				}
			})
		}
	}
	if _, err := loadConfig(configFile(t, `{"authtoken":"synthetic-secret","url":"http://example.ngrok-free.app"}`)); err == nil {
		t.Fatal("public HTTP must fail")
	}
}
