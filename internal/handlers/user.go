package handlers

import (
	"encoding/json"
	"microblog/internal/models"
	"microblog/internal/service"
	"net/http"
)

type UserHandler struct {
	Service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{Service: s}
}

func RegisterUserRoutes(h *UserHandler) {
	http.HandleFunc("POST /users", h.Register)

}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := &models.User{}
	if err := json.NewDecoder(r.Body).Decode(user); err != nil {

		http.Error(w, "Invalid request: bad JSON format", http.StatusBadRequest)
		return
	}

	if err := h.Service.Register(user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)

}
