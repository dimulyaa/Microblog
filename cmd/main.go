package main

import (
	"microblog/internal/handlers"
	"microblog/internal/service"
	"net/http"
)

func main() {

	userService := service.NewUserService()
	postService := service.NewPostService()

	userHandler := handlers.NewUserHandler(userService)
	postHandler := handlers.NewPostHandler(postService)

	handlers.RegisterUserRoutes(userHandler)
	handlers.RegisterPostRoutes(postHandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}

}
