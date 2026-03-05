package service

import (
	"microblog/internal/models"
	"testing"
)

func TestRegister(t *testing.T) {
	srv := NewUserService()

	user := &models.User{

		Username: "alice",
	}

	if err := srv.Register(user); err != nil {

		t.Fatalf("expected no error, got %v", err)
	}
	if len(srv.Users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(srv.Users))
	}

	if _, ok := srv.Users["alice"]; !ok {
		t.Fatalf("expected user with Username alice in map")
	}

	if user.ID == "" {
		t.Fatalf("expected generated ID, got empty")
	}
}

func TestRegisterDuplicate(t *testing.T) {
	srv := NewUserService()

	u1 := &models.User{Username: "alice"}
	if err := srv.Register(u1); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	u2 := &models.User{Username: "alice"}
	if err := srv.Register(u2); err == nil {
		t.Fatalf("expected error, got nil")
	}

	if len(srv.Users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(srv.Users))
	}
}
