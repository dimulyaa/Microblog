package handlers

import (
	"microblog/internal/service"
	"net/http"
)

func RegisterPostRoutes(p *service.PostService) {
	http.HandleFunc("POST /posts", p.Post)
	http.HandleFunc("GET /posts", p.GetAllPosts)
	http.HandleFunc("POST /posts/{id}/likes", p.PostLike)

}
