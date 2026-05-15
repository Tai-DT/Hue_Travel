package config

import (
	"strings"
	"testing"
)

func TestValidateRejectsDefaultJWTSecretEvenIfNotInStrictMode(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			StrictMode: false,
		},
		JWT: JWTConfig{
			Secret: "change-me-in-production",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation to fail when JWT_SECRET is default, regardless of strict mode")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET in validation error, got %v", err)
	}
}
