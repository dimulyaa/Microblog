package service

import (
	"encoding/json"
	"microblog/internal/models"
	"net/http"
)

type PostService struct {
	Posts []*models.Post
}

func NewPostService() *PostService {
	return &PostService{
		Posts: make([]*models.Post, 0),
	}

}

func (p *PostService) Post(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	post := &models.Post{}

	if err := json.NewDecoder(r.Body).Decode(post); err != nil {

		http.Error(w, "Некорректный запрос: неверный формат JSON"+err.Error(), http.StatusBadRequest)
		return
	}

	p.Posts = append(p.Posts, post)

}

func (p *PostService) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewEncoder(w).Encode(p.Posts); err != nil {

		http.Error(w, "Ошибка: не удалось отправить данные "+err.Error(), http.StatusInternalServerError)
		return
	}

}

func (p *PostService) PostLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	found := false
	id := r.PathValue("id")
	for _, post := range p.Posts {
		if post.ID == id {
			post.Likes = append(post.Likes, id)
			w.WriteHeader(http.StatusOK)
			found = true
		}
	}
	if !found {
		http.Error(w, "Пост с таким id не найден", http.StatusBadRequest)

	}
}
