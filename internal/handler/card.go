package handler

import (
	"bank-api/internal/pkg/logger"
	"context"
	"encoding/json"
	"net/http"
)

// 1. Описываем интерфейс сервиса карт
type CardService interface {
	CreateCard(ctx context.Context, accountID, userID string) (map[string]string, error)
	GetUserCards(ctx context.Context, accountID, userID string) ([]map[string]interface{}, error)
}

// 2. Структура хендлера
type CardHandler struct {
	cardService CardService
}

// 3. Конструктор
func NewCardHandler(s CardService) *CardHandler {
	return &CardHandler{cardService: s}
}

// 4. Метод создания карты (ЭТОТ КОД ТЕБЕ НУЖЕН)
func (h *CardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID string `json:"account_id"`
	}

	// Читаем входной JSON
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}

	// Получаем userID из JWT контекста
	userID, ok := r.Context().Value("userID").(string)
	if !ok {
		respondError(w, http.StatusUnauthorized, "Пользователь не авторизован")
		return
	}

	// Вызываем сервис выпуска карты
	cardData, err := h.cardService.CreateCard(r.Context(), req.AccountID, userID)
	if err != nil {
		logger.Log.Errorf("Ошибка выпуска карты: %v", err)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// ОТПРАВЛЯЕМ ДАННЫЕ КАРТЫ В ОТВЕТЕ
	respondJSON(w, http.StatusOK, cardData)
}

// Метод получения списка карт
func (h *CardHandler) GetCards(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	userID := r.Context().Value("userID").(string)

	cards, err := h.cardService.GetUserCards(r.Context(), accountID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, cards)
}
