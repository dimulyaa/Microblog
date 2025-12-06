package handlers

import (
	"encoding/json"
	"microblog/internal/models"
	"microblog/internal/service"
	"net/http"
)

type PostHandler struct {
	Service *service.PostService
}

func NewPostHandler(s *service.PostService) *PostHandler {

	return &PostHandler{Service: s}
}

func RegisterPostRoutes(h *PostHandler) {
	http.HandleFunc("POST /posts", h.CreatePost)
	http.HandleFunc("GET /posts", h.GetAllPosts)
	http.HandleFunc("POST /posts/{id}/likes", h.PostLike)

}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	post := &models.Post{}
	if err := json.NewDecoder(r.Body).Decode(post); err != nil {

		http.Error(w, "Invalid request: bad JSON format", http.StatusBadRequest)
		return
	}

	if err := h.Service.CreatePost(post); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)

}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	posts := h.Service.GetAllPosts()
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		http.Error(w, "Failed to encode posts", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) PostLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")

	if userID == "" {
		http.Error(w, "Missing X-User-ID header", http.StatusBadRequest)

		return
	}

	if err := h.Service.PostLike(postID, userID); err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)

}
