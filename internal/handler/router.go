package handler

import (
	"bank-api/internal/middleware" // Путь к твоему middleware с JWT
	"net/http"

	"github.com/gorilla/mux"
)

// NewRouter принимает все наши обработчики и возвращает готовый мультиплексор (роутер)
func NewRouter(authH *AuthHandler, accH *AccountHandler, cardH *CardHandler, credH *CreditHandler) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Bank API запущен! Используйте /api/v1/ эндпойнты."))
	}).Methods("GET")

	// === ПУБЛИЧНЫЕ МАРШРУТЫ (без токена) ===
	public := r.PathPrefix("/api/v1").Subrouter()
	public.HandleFunc("/register", authH.Register).Methods("POST")
	public.HandleFunc("/login", authH.Login).Methods("POST")

	// === ЗАЩИЩЕННЫЕ МАРШРУТЫ (требуют JWT токен) ===
	protected := r.PathPrefix("/api/v1").Subrouter()
	protected.Use(middleware.AuthMiddleware) // Подключаем проверку JWT

	// Счета
	protected.HandleFunc("/accounts", accH.CreateAccount).Methods("POST")
	protected.HandleFunc("/accounts/{accountId}/predict", accH.PredictBalance).Methods("GET")

	// Операции с деньгами
	protected.HandleFunc("/transfer", accH.Transfer).Methods("POST")
	protected.HandleFunc("/deposit", accH.Deposit).Methods("POST")

	// Карты
	protected.HandleFunc("/cards", cardH.CreateCard).Methods("POST")
	protected.HandleFunc("/cards", cardH.GetCards).Methods("GET")

	// Кредиты
	protected.HandleFunc("/credits", credH.IssueCredit).Methods("POST")
	protected.HandleFunc("/credits/{creditId}/schedule", credH.GetSchedule).Methods("GET")

	// Аналитика
	protected.HandleFunc("/analytics", accH.GetAnalytics).Methods("GET")

	return r
}
