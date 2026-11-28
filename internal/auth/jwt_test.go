package auth

import (
	"net/http"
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

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		want    string
		wantErr bool
	}{
		{"valid", "Bearer abc.def.ghi", "abc.def.ghi", false},
		{"extra whitespace", "Bearer   abc  ", "abc", false},
		{"missing header", "", "", true},
		{"wrong scheme", "Basic abc", "", true},
		{"no space after Bearer", "Bearerabc", "", true},
		{"empty token", "Bearer ", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := http.Header{}
			if tc.header != "" {
				h.Set("Authorization", tc.header)
			}
			got, err := GetBearerToken(h)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
