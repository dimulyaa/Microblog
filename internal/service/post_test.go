package service

import (
	"microblog/internal/models"
	"testing"
)

func TestCreatePost(t *testing.T) {

	srv := NewPostService()

	post := &models.Post{
		ID:      "1",
		Author:  "alice",
		Content: "hello",
	}

	if err := srv.CreatePost(post); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(srv.Posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(srv.Posts))
	}

	if srv.Posts[0].ID != "1" {
		t.Fatalf("expected post ID=1, got %s", srv.Posts[0].ID)
	}
}

func TestCreatePostInvalid(t *testing.T) {

	srv := NewPostService()

	post := &models.Post{
		ID:      "",
		Author:  "alice",
		Content: "hello",
	}

	if err := srv.CreatePost(post); err == nil {

		t.Fatalf("expected error, got nil")
	}

	if len(srv.Posts) != 0 {
		t.Fatalf("expected 0 posts, got %d", len(srv.Posts))
	}

}

func TestGetAllPosts(t *testing.T) {

	srv := NewPostService()

	_ = srv.CreatePost(&models.Post{ID: "1", Author: "a", Content: "c1"})
	_ = srv.CreatePost(&models.Post{ID: "2", Author: "b", Content: "c2"})

	posts := srv.GetAllPosts()

	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
}

func TestPostLike(t *testing.T) {

	srv := NewPostService()

	_ = srv.CreatePost(&models.Post{ID: "1", Author: "a", Content: "c"})

	if err := srv.PostLike("1", "user-1"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

}

func TestPostLikeInvalid(t *testing.T) {
	srv := NewPostService()

	if err := srv.PostLike("unknown", "user-1"); err == nil {
		t.Fatalf("expected error, got nil")
	}
}
