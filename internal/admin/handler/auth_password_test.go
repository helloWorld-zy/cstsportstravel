package handler

import (
	"testing"

	"github.com/travel-booking/server/internal/admin/service"
)

// TestPasswordHashVerifyRoundTrip is a REAL round-trip test for R003/R004:
// it hashes a password with the production service.HashPassword function and
// verifies it with the production verifyPassword function used by the login
// handler. The previous test suite for this area (rbac_test.go) only checked
// that a hash started with "$argon2id$" and never actually verified a real
// password against its own hash, which is exactly how the hex/base64 encoding
// mismatch (R003) went undetected: hashing and verifying used different byte
// encodings, so every real login would have failed even though the hash
// "looked" correct.
func TestPasswordHashVerifyRoundTrip(t *testing.T) {
	t.Run("correct password verifies successfully", func(t *testing.T) {
		hash := service.HashPassword("Str0ngP@ssw0rd!")
		if !verifyPassword("Str0ngP@ssw0rd!", hash) {
			t.Fatal("expected correct password to verify against its own hash, but it did not " +
				"(this is exactly the R003 hex/base64 encoding mismatch bug)")
		}
	})

	t.Run("incorrect password fails verification", func(t *testing.T) {
		hash := service.HashPassword("Str0ngP@ssw0rd!")
		if verifyPassword("wrong-password", hash) {
			t.Fatal("expected incorrect password to fail verification")
		}
	})

	t.Run("empty hash fails verification", func(t *testing.T) {
		if verifyPassword("anything", "") {
			t.Fatal("expected empty hash to fail verification")
		}
	})

	t.Run("R004: non-standard hash format fails closed, not open", func(t *testing.T) {
		// Previously verifyPassword returned true for ANY non-empty string
		// that didn't parse as a standard $argon2id$ hash — an authentication
		// bypass. It must now fail closed.
		if verifyPassword("any-password-at-all", "not-a-real-argon2-hash") {
			t.Fatal("expected malformed hash to be rejected (fail closed), but authentication succeeded (fail open)")
		}
	})

	t.Run("many random passwords all round-trip correctly", func(t *testing.T) {
		passwords := []string{"a", "12345678", "correct horse battery staple", "密码测试123!@#"}
		for _, pwd := range passwords {
			hash := service.HashPassword(pwd)
			if !verifyPassword(pwd, hash) {
				t.Errorf("password %q failed to verify against its own hash", pwd)
			}
		}
	})
}
