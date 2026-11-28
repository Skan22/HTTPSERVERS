package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	id := uuid.New()
	tok, err := MakeJWT(id, "secret", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT: %v", err)
	}
	got, err := ValidateJWT(tok, "secret")
	if err != nil {
		t.Fatalf("ValidateJWT: %v", err)
	}
	if got != id {
		t.Errorf("got %v, want %v", got, id)
	}
}

func TestValidateJWTExpired(t *testing.T) {
	tok, err := MakeJWT(uuid.New(), "secret", -time.Minute)
	if err != nil {
		t.Fatalf("MakeJWT: %v", err)
	}
	if _, err := ValidateJWT(tok, "secret"); err == nil {
		t.Error("expected expired token to be rejected")
	}
}

func TestValidateJWTWrongSecret(t *testing.T) {
	tok, err := MakeJWT(uuid.New(), "secret", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT: %v", err)
	}
	if _, err := ValidateJWT(tok, "other"); err == nil {
		t.Error("expected token signed with a different secret to be rejected")
	}
}

func TestValidateJWTGarbage(t *testing.T) {
	if _, err := ValidateJWT("not.a.jwt", "secret"); err == nil {
		t.Error("expected malformed token to be rejected")
	}
}
