package config

import "testing"

func TestEnvOrDefault(t *testing.T) {
	t.Setenv("ALATES_TEST_KEY", "")
	if got := envOrDefault("ALATES_TEST_KEY", ":8080"); got != ":8080" {
		t.Fatalf("expected fallback :8080, got %q", got)
	}

	t.Setenv("ALATES_TEST_KEY", ":9090")
	if got := envOrDefault("ALATES_TEST_KEY", ":8080"); got != ":9090" {
		t.Fatalf("expected override :9090, got %q", got)
	}
}
