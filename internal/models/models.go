package models

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

// User - модель пользователя
type User struct {
	ID           string    `json:"id,omitempty"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Password     string    `json:"password,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

// Account - банковский счет
type Account struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}

// Валидация полей
func (u *User) Validate() error {
	u.Username = strings.TrimSpace(u.Username)
	u.Email = strings.TrimSpace(u.Email)

	if len(u.Username) < 3 {
		return errors.New("username должен содержать минимум 3 символа")
	}

	if !isValidUsername(u.Username) {
		return errors.New("username содержит недопустимые символы")
	}

	if _, err := mail.ParseAddress(u.Email); err != nil {
		return errors.New("некорректный формат email")
	}

	if len(u.Password) < 8 {
		return errors.New("пароль должен быть не менее 8 символов")
	}

	return nil
}

func isValidUsername(username string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	return re.MatchString(username)
}

// Структуры запросов/ответов для API
type TransferRequest struct {
	FromAccountID string  `json:"from_account_id"`
	ToAccountID   string  `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

type CreditRequest struct {
	AccountID  string  `json:"account_id"`
	Amount     float64 `json:"amount"`
	TermMonths int     `json:"term_months"`
}
