package service

import (
	"microblog/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPost(t *testing.T) {
	srv := NewPostService()

	post := &models.Post{ID: "1", Author: "user", Content: "Hello"}

	srv.Posts = append(srv.Posts, post)

	if len(srv.Posts) != 1 {
		t.Error("Expected 1 post, got :", len(srv.Posts))
	}
	if srv.Posts[0].Content != "Hello" {
		t.Error("Expected content 'Hello', got :", srv.Posts[0].Content)
	}
}

func TestGetAllPosts(t *testing.T) {
	srv := NewPostService()
	srv.Posts = append(srv.Posts, &models.Post{ID: "1", Author: "user", Content: "Hello"})

	req := httptest.NewRequest("GET", "/posts", nil)
	rr := httptest.NewRecorder()
	srv.GetAllPosts(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d", rr.Code)
	}
}

func TestPostLike(t *testing.T) {
	srv := NewPostService()

	srv.Posts = append(srv.Posts, &models.Post{ID: "42"})

	req := httptest.NewRequest("POST", "/postlike/42/like", nil)
	req.SetPathValue("id", "42")

	rr := httptest.NewRecorder()
	srv.PostLike(rr, req)

	if len(srv.Posts[0].Likes) != 1 {
		t.Errorf("Expected 1 like, got %d", len(srv.Posts[0].Likes))
	}
	if srv.Posts[0].Likes[0] != "42" {
		t.Errorf("Expected like with id '42', got %v", srv.Posts[0].Likes[0])
	}
}
