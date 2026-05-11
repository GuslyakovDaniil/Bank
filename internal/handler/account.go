package handler

import (
	"bank-api/internal/models"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// 1. Описываем, что должен уметь сервис счетов
type AccountService interface {
	CreateAccount(ctx context.Context, userID string) (string, error)
	CheckAccountOwnership(ctx context.Context, accountID, userID string) (bool, error)
	Transfer(ctx context.Context, fromID, toID string, amount float64) error
	PredictBalance(ctx context.Context, accountID string, days int) (float64, error)
	Deposit(ctx context.Context, accountID string, amount float64) error
	GetAnalytics(ctx context.Context, accountID string) (map[string]interface{}, error)
}

// 2. Структура хендлера
type AccountHandler struct {
	accountService AccountService
}

// 3. Конструктор (теперь main.go его увидит)
func NewAccountHandler(s AccountService) *AccountHandler {
	return &AccountHandler{accountService: s}
}

// 4. Методы обработки запросов
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	id, err := h.accountService.CreateAccount(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка создания")
		return
	}
	respondJSON(w, http.StatusCreated, map[string]string{"account_id": id})
}

func (h *AccountHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req models.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}

	userID := r.Context().Value("userID").(string)

	// Проверка прав доступа
	isOwner, _ := h.accountService.CheckAccountOwnership(r.Context(), req.FromAccountID, userID)
	if !isOwner {
		respondError(w, http.StatusForbidden, "Это не ваш счет")
		return
	}

	if err := h.accountService.Transfer(r.Context(), req.FromAccountID, req.ToAccountID, req.Amount); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Перевод выполнен"})
}

func (h *AccountHandler) PredictBalance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accID := vars["accountId"]
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))

	prediction, err := h.accountService.PredictBalance(r.Context(), accID, days)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]float64{"predicted_balance": prediction})
}

// Добавляем пустые заглушки для остальных методов, чтобы роутер не ругался
func (h *AccountHandler) Deposit(w http.ResponseWriter, r *http.Request)      {}
func (h *AccountHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {}
