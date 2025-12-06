package service

import (
	"fmt"
	"microblog/internal/models"
)

type UserService struct {
	Users map[string]*models.User
}

func NewUserService() *UserService {
	return &UserService{
		Users: make(map[string]*models.User),
	}

}

func (u *UserService) Register(user *models.User) error {

	if user.ID == "" || user.Username == "" {

		return fmt.Errorf("invalid user data")
	}

	u.Users[user.ID] = user

	return nil

}
