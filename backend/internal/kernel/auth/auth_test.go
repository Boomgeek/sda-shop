package auth

import (
	"errors"
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	m := NewTokenMaker("test-secret")
	token, err := m.Issue(42, "admin")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 42 || claims.Role != "admin" {
		t.Fatalf("want {42 admin}, got %+v", claims)
	}
}

func TestVerifyWrongSecret(t *testing.T) {
	token, _ := NewTokenMaker("a").Issue(1, "customer")
	if _, err := NewTokenMaker("b").Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("want ErrInvalidToken, got %v", err)
	}
}

func TestVerifyExpired(t *testing.T) {
	m := NewTokenMaker("s")
	token, _ := m.Issue(1, "customer")
	m.now = func() time.Time { return time.Now().Add(TokenTTL + time.Minute) }
	if _, err := m.Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("want ErrInvalidToken, got %v", err)
	}
}

func TestPassword(t *testing.T) {
	hash, err := HashPassword("password1234")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "password1234") {
		t.Fatal("want match")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatal("want no match")
	}
}
