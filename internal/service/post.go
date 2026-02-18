package service

import (
	"fmt"
	"microblog/internal/models"
)

type PostService struct {
	Posts []*models.Post
}

func NewPostService() *PostService {
	return &PostService{
		Posts: make([]*models.Post, 0),
	}

}

func (p *PostService) CreatePost(post *models.Post) error {

	if post.ID == "" || post.Author == "" || post.Content == "" {
		return fmt.Errorf("invalid post data")
	}

	p.Posts = append(p.Posts, post)

	return nil

}

func (p *PostService) GetAllPosts() []*models.Post {

	return p.Posts
}

func (p *PostService) PostLike(postID, userID string) error {

	for _, post := range p.Posts {
		if post.ID == postID {
			post.Likes = append(post.Likes, userID)

			return nil
		}
	}

	return fmt.Errorf("post not found")
}
