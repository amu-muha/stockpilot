package auth

import "testing"

func TestEmailAndPasswordValidation(t *testing.T) {
	if !isValidEmail("john@example.com") {
		t.Fatal("expected valid email")
	}
	if isValidEmail("not-an-email") {
		t.Fatal("expected invalid email")
	}
	if !isStrongPassword("StrongPass123") {
		t.Fatal("expected strong password")
	}
	if isStrongPassword("short") {
		t.Fatal("expected weak password")
	}
	if got := normalizeEmail("  JOHN@Example.COM "); got != "john@example.com" {
		t.Fatalf("normalizeEmail = %q, want john@example.com", got)
	}
}

