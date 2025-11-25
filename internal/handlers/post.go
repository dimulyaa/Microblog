package handlers

import (
	"microblog/internal/service"
	"net/http"
)

func RegistRoutesPost(p *service.PostService) {
	http.HandleFunc("POST /posts", p.Post)
	http.HandleFunc("GET /GetAllPost", p.GetAllPosts)
	http.HandleFunc("POST /Postlike/{id}/like", p.PostLike)

}
