package handlers

import (
	"microblog/internal/service"
	"net/http"
)

func RegisterUserRoutes(u *service.UserService) {
	http.HandleFunc("POST /users", u.Register)

}
