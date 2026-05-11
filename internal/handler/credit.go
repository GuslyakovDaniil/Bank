package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type CreditService interface {
	IssueCredit(ctx context.Context, accountID, userID string, amount float64, months int) (string, error)
}

type CreditHandler struct {
	creditService CreditService
}

func NewCreditHandler(s CreditService) *CreditHandler {
	return &CreditHandler{creditService: s}
}

func (h *CreditHandler) IssueCredit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID string  `json:"account_id"`
		Amount    float64 `json:"amount"`
		Months    int     `json:"months"`
	}

	// Декодируем входящий JSON
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}

	// Получаем userID из JWT (проверка прав)
	userID, ok := r.Context().Value("userID").(string)
	if !ok {
		respondError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	// Вызываем бизнес-логику сервиса
	creditID, err := h.creditService.IssueCredit(r.Context(), req.AccountID, userID, req.Amount, req.Months)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{
		"credit_id": creditID,
		"status":    "approved",
		"message":   "Кредит успешно оформлен, средства зачислены на счет",
	})
}

func (h *CreditHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	creditID := vars["creditId"]
	respondJSON(w, http.StatusOK, map[string]string{"credit_id": creditID, "info": "график платежей в разработке"})
}
