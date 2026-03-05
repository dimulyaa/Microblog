package handlers // HTTP-слой постов

import (
	"encoding/json" // JSON
	"errors"
	"microblog/internal/models"  // модели
	"microblog/internal/service" // сервис
	"net/http"                   // HTTP
)

type PostHandler struct { // handler постов
	Service *service.PostService // зависимость: сервис постов
}

func NewPostHandler(s *service.PostService) *PostHandler { // конструктор
	return &PostHandler{Service: s} // кладём сервис
}

func RegisterPostRoutes(h *PostHandler) { // регистрируем роуты по ТЗ
	http.HandleFunc("POST /posts", h.CreatePost)         // ТЗ: POST /posts
	http.HandleFunc("GET /posts", h.GetAllPosts)         // ТЗ: GET /posts
	http.HandleFunc("POST /posts/{id}/like", h.PostLike) // ТЗ: POST /posts/{id}/like
}

// запрос на создание поста: по ТЗ достаточно author + text
type createPostReq struct {
	Author string `json:"author"` // {"author":"..."}
	Text   string `json:"Text"`   // {"text":"..."}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var req createPostReq // переменная под входящий JSON

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { // парсим JSON
		http.Error(w, "Invalid request: bad JSON format", http.StatusBadRequest) // 400
		return
	}

	post := models.Post{Author: req.Author, Text: req.Text} // создаём Post без ID (ID сделает сервис)

	if err := post.ValidateForCreate(); err != nil { // валидируем поля
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 если плохие данные
		return
	}

	if err := h.Service.CreatePost(&post); err != nil { // создаём пост в сервисе (там присвоится ID)
		http.Error(w, err.Error(), http.StatusInternalServerError) // 500 если ошибка
		return
	}

	w.Header().Set("Content-Type", "application/json") // ответ JSON
	w.WriteHeader(http.StatusCreated)                  // 201 Created
	_ = json.NewEncoder(w).Encode(post)                // отдаём созданный пост
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	posts := h.Service.GetAllPosts() // берём все посты из сервиса

	w.Header().Set("Content-Type", "application/json") // ответ JSON
	w.WriteHeader(http.StatusOK)                       // 200 OK
	_ = json.NewEncoder(w).Encode(posts)               // отдаём список постов
}

func (h *PostHandler) PostLike(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")

	err := h.Service.PostLike(postID, userID)
	if err != nil {
		if errors.Is(err, service.ErrPostNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound) // 404
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError) // 500
		return
	}

	w.WriteHeader(http.StatusOK)
}
