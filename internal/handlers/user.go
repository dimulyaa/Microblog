package handlers // HTTP-слой: принимает запросы и отдаёт ответы

import (
	"encoding/json" // для чтения/записи JSON
	"errors"
	"microblog/internal/models"  // модели
	"microblog/internal/service" // сервисы
	"net/http"                   // HTTP сервер
)

type UserHandler struct { // handler для пользователей
	Service *service.UserService // зависимость: сервис пользователей
}

func NewUserHandler(s *service.UserService) *UserHandler { // конструктор
	return &UserHandler{Service: s} // сохраняем сервис внутрь handler
}

func RegisterUserRoutes(h *UserHandler) { // регистрируем роуты пользователей
	http.HandleFunc("POST /register", h.Register) // ТЗ: POST /register
}

// request-структура для /register: строго по ТЗ принимаем только username
type registerReq struct {
	Username string `json:"username"` // ждём {"username":"..."}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) { // обработчик регистрации
	var req registerReq // создаём переменную для запроса

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { // пытаемся распарсить JSON из body
		http.Error(w, "Invalid request: bad JSON format", http.StatusBadRequest) // 400 если JSON плохой
		return                                                                   // прекращаем обработку
	}

	user := models.User{Username: req.Username} // создаём пользователя только с username

	if err := user.ValidateForRegister(); err != nil { // валидируем username
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 если username не подходит
		return
	}

	if err := h.Service.Register(&user); err != nil { // регистрируем в сервисе (там генерится ID)
		if errors.Is(err, service.ErrUserExists) {
			http.Error(w, err.Error(), http.StatusConflict) // 409 если username занят
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError) // // 500 если что-то пошло не так
		return

	}

	w.Header().Set("Content-Type", "application/json") // говорим клиенту: ответ будет JSON
	w.WriteHeader(http.StatusCreated)                  // 201 Created — создан ресурс
	_ = json.NewEncoder(w).Encode(user)                // отправляем JSON с созданным user (включая ID)
}
