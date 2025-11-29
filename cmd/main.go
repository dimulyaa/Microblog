package main

import (
	"microblog/internal/handlers"
	"microblog/internal/service"
	"net/http"
)

func main() {

	userService := service.NewUserService()
	postService := service.NewPostService()
	handlers.RegisterUserRoutes(userService)
	handlers.RegisterPostRoutes(postService)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}

}
