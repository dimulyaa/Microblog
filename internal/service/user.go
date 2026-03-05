package service

import (
	"fmt"                       // fmt нужен, чтобы делать строку из числа (ID)
	"microblog/internal/models" // подключаем модели
)

type UserService struct { // сервис пользователей (хранит состояние в памяти)
	Users  map[string]*models.User // карта: ключ = username, значение = указатель на User
	nextID int                     // счётчик для генерации новых ID
}

func NewUserService() *UserService { // конструктор сервиса
	return &UserService{ // возвращаем указатель на новый UserService
		Users:  make(map[string]*models.User), // создаём пустую map
		nextID: 1,                             // начинаем ID с 1
	}
}

func (u *UserService) Register(user *models.User) error { // регистрация пользователя
	// 1) проверяем: есть ли уже такой username
	if _, ok := u.Users[user.Username]; ok {
		return ErrUserExists
	}
	// генерируем ID внутри сервиса (клиент не должен присылать ID)
	user.ID = fmt.Sprintf("%d", u.nextID) // превращаем число nextID в строку и кладём в user.ID
	u.nextID++                            // увеличиваем счётчик на 1 для следующего пользователя

	// строго по ТЗ: хранить в map[string]*User по username
	u.Users[user.Username] = user // кладём пользователя в map по ключу username

	return nil // ошибок нет
}

// func (u *UserService) Register(user *models.User) error {

// 	if user.Username == "" {
// 		return fmt.Errorf("username is empty")
// 	}
// 	if _, exists := u.Users[user.Username]; exists {
// 		return fmt.Errorf("user already exists")
// 	}
// 	user.ID = fmt.Sprintf("%d", u.nextID)
// 	u.nextID++

// 	u.Users[user.Username] = user

// 	return nil
// }
