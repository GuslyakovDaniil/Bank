package handler

import (
	"bank-api/internal/models"
	"context"
	"encoding/json"
	"net/http"
)

// 1. Обязательно объявляем интерфейс (чего хендлер ждет от сервиса)
type AuthService interface {
	Register(ctx context.Context, user *models.User) error
	Login(ctx context.Context, email, password string) (string, error)
}

// 2. Объявляем структуру хендлера
type AuthHandler struct {
	authService AuthService
}

// 3. Конструктор
func NewAuthHandler(s AuthService) *AuthHandler {
	return &AuthHandler{authService: s}
}

// 4. Вспомогательные функции (они нужны всем хендлерам в этой папке)
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// 5. Сами эндпоинты
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}

	if err := h.authService.Register(r.Context(), &user); err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{"status": "success"})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}

	token, err := h.authService.Login(r.Context(), credentials.Email, credentials.Password)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Неверные данные")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"token": token})
}
