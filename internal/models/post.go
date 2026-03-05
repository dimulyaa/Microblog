package models // пакет моделей

import "errors" // для создания ошибок

type Post struct { // структура поста
	ID     string   `json:"id"`     // id поста в JSON
	Author string   `json:"author"` // автор поста
	Text   string   `json:"text"`   // текст поста
	Likes  []string `json:"likes"`  // список лайков (строки, например userID)
}

func (p Post) ValidateForCreate() error { // проверка данных для создания поста
	if p.Author == "" { // если автор пустой
		return errors.New("author is empty") // ошибка
	}
	if p.Text == "" { // если контент пустой
		return errors.New("text is empty") // ошибка
	}
	return nil // всё ок
}
