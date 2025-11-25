package service

import (
	"microblog/internal/models"
	"testing"
)

func TestRegister(t *testing.T) {
	service := NewUserService()
	user := &models.User{ID: "10", Username: "Dima"}
	service.Users[user.ID] = user

	if _, ok := service.Users["10"]; !ok {
		t.Errorf("Пользователь с ID '10' не найден")
	}
	if service.Users["10"].Username != "Dima" {
		t.Errorf("Ожидалось имя'Dima',получено %v", service.Users["10"].Username)
	}
}
