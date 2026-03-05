package service // бизнес-логика постов

import (
	"fmt"                       // для генерации ID
	"microblog/internal/models" // модели
)

type PostService struct { // сервис постов
	Posts  []*models.Post // срез указателей на посты (храним все посты)
	nextID int            // счётчик для ID постов
}

func NewPostService() *PostService { // конструктор
	return &PostService{ // возвращаем новый сервис
		Posts:  make([]*models.Post, 0), // пустой срез постов
		nextID: 1,                       // стартовый ID
	}
}

func (p *PostService) CreatePost(post *models.Post) error { // создание поста
	post.ID = fmt.Sprintf("%d", p.nextID) // генерим ID поста внутри сервиса
	p.nextID++                            // увеличиваем счётчик

	if post.Likes == nil { // если лайки не заданы (nil)
		post.Likes = []string{} // делаем пустой список лайков
	}

	p.Posts = append(p.Posts, post) // добавляем пост в конец списка постов
	return nil                      // ошибок нет
}

func (p *PostService) GetAllPosts() []*models.Post { // получить все посты (фид)
	return p.Posts // просто возвращаем срез
}

func (p *PostService) PostLike(postID, userID string) error { // лайк по id
	for _, post := range p.Posts { // пробегаемся по всем постам
		if post.ID == postID { // нашли пост с нужным id
			if userID == "" { // если юзер не передан (ТЗ не требует auth)
				userID = "anonymous" // ставим условного "анонима"
			}
			post.Likes = append(post.Likes, userID) // добавляем лайк в список
			return nil                              // лайк поставили — ошибок нет
		}
	}
	return fmt.Errorf("post not found") // если не нашли пост — ошибка
}
