package service

import (
	"microblog/internal/models"
	"testing"
)

func TestRegister(t *testing.T) {
	srv := NewUserService()

	user := &models.User{

		ID:       "u1",
		Username: "alice",
	}

	if err := srv.Register(user); err != nil {

		t.Fatalf("expected no error, got %v", err)
	}
	if len(srv.Users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(srv.Users))
	}

	if _, ok := srv.Users["u1"]; !ok {
		t.Fatalf("expected user with ID u1 in map")
	}
}

func TestRegisterInvalid(t *testing.T) {

	srv := NewUserService()

	user := &models.User{

		ID:       "",
		Username: "alice",
	}

	if err := srv.Register(user); err == nil {
		t.Fatalf("expected error, got nil")
	}

	if len(srv.Users) != 0 {
		t.Fatalf("expected 0 users, got %d", len(srv.Users))
	}
}
