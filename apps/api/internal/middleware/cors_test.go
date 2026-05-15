package middleware

import (
	"testing"
)

func TestIsOriginAllowedRejectsMaliciousLocalhost(t *testing.T) {
	allowedOrigins := []string{"https://huetravel.vn"}

	// This should be rejected, but strings.HasPrefix will allow it
	malicious := "http://localhost:8080.attacker.com"

	if isOriginAllowed(malicious, allowedOrigins) {
		t.Error("expected isOriginAllowed to reject malicious localhost subdomain")
	}
}
