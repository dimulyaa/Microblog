package service

import (
	"microblog/internal/models"
	"testing"
)

func TestCreatePost(t *testing.T) {

	srv := NewPostService()

	post := &models.Post{
		Author: "alice",
		Text:   "hello",
	}

	if err := srv.CreatePost(post); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(srv.Posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(srv.Posts))
	}

	if post.ID == "" {
		t.Fatalf("expected generated post ID, got empty")
	}
}

func TestGetAllPosts(t *testing.T) {

	srv := NewPostService()

	if err := srv.CreatePost(&models.Post{Author: "a", Text: "c1"}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := srv.CreatePost(&models.Post{Author: "b", Text: "c2"}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	posts := srv.GetAllPosts()

	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
}

func TestPostLike(t *testing.T) {

	srv := NewPostService()

	post := &models.Post{Author: "b", Text: "c2"}
	if err := srv.CreatePost(post); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := srv.PostLike(post.ID, "user-1"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// И ВОТ ЭТО важно: проверить, что лайк реально добавился
	if len(srv.Posts[0].Likes) != 1 {
		t.Fatalf("expected 1 like, got %d", len(srv.Posts[0].Likes))
	}
	if srv.Posts[0].Likes[0] != "user-1" {
		t.Fatalf("expected like from user-1, got %s", srv.Posts[0].Likes[0])
	}
}

func TestPostLikeInvalid(t *testing.T) {
	srv := NewPostService()

	if err := srv.PostLike("unknown", "user-1"); err == nil {
		t.Fatalf("expected error, got nil")
	}
}
