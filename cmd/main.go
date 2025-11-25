package main

import (
	"microblog/internal/handlers"
	"microblog/internal/service"
	"net/http"
)

func main() {

	ServiceUser := service.NewUserService()
	ServicePost := service.NewPostService()
	handlers.RegistRoutesUser(ServiceUser)
	handlers.RegistRoutesPost(ServicePost)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}

}
