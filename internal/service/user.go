package service

import (
	"encoding/json"
	"microblog/internal/models"
	"net/http"
)

type UserService struct {
	Users map[string]*models.User
}

func NewUserService() *UserService {
	return &UserService{
		Users: make(map[string]*models.User),
	}

}

func (u *UserService) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user := &models.User{}

	if err := json.NewDecoder(r.Body).Decode(user); err != nil {

		http.Error(w, "Некорректный запрос: неверный формат JSON"+err.Error(), http.StatusBadRequest)
		return
	}

	u.Users[user.ID] = user

}
