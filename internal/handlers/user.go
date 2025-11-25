package handlers

import (
	"microblog/internal/service"
	"net/http"
)

func RegistRoutesUser(u *service.UserService) {
	http.HandleFunc("POST /Register", u.Register)

}
