package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("TODO_DB_DSN", "postgres://example/test")
	t.Setenv("TODO_HTTP_ADDR", "")
	cfg, err := Load()
	if err != nil || cfg.Addr != ":8080" || cfg.DB_DSN != "postgres://example/test" {
		t.Fatalf("unexpected config: %v", err)
	}
	t.Setenv("TODO_HTTP_ADDR", "127.0.0.1:9000")
	cfg, err = Load()
	if err != nil || cfg.Addr != "127.0.0.1:9000" {
		t.Fatalf("unexpected HTTP address: %v", err)
	}
	t.Setenv("TODO_DB_DSN", "   ")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing DSN error")
	}
}
