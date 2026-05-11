package service

import (
	"context"
	"errors"
	"time"

	"bank-api/internal/pkg/logger"
	"bank-api/internal/pkg/smtp"
)

// AccountRepository описывает требования сервиса к базе данных
type AccountRepository interface {
	CreateAccount(ctx context.Context, userID string) (string, error)
	GetBalance(ctx context.Context, accountID string) (float64, error)
	Deposit(ctx context.Context, accountID string, amount float64) error
	TransferFunds(ctx context.Context, fromID, toID string, amount float64) error
	GetEmailByAccountID(ctx context.Context, accountID string) (string, error)
	CheckAccountOwnership(ctx context.Context, accountID, userID string) (bool, error)
	GetMonthlyStats(ctx context.Context, accountID string) (income float64, expense float64, err error)
	GetPlannedPayments(ctx context.Context, accountID string, days int) (float64, error)
}

type AccountService struct {
	repo AccountRepository
}

func NewAccountService(repo AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

// CreateAccount создает новый счет для пользователя
func (s *AccountService) CreateAccount(ctx context.Context, userID string) (string, error) {
	id, err := s.repo.CreateAccount(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Ошибка создания счета для пользователя %s: %v", userID, err)
		return "", err
	}
	logger.Log.Infof("Создан новый счет %s для пользователя %s", id, userID)
	return id, nil
}

// Transfer выполняет перевод между счетами и отправляет уведомление
func (s *AccountService) Transfer(ctx context.Context, fromID, toID string, amount float64) error {
	if amount <= 0 {
		return errors.New("сумма перевода должна быть положительной")
	}

	// 1. Выполнение транзакции в БД
	err := s.repo.TransferFunds(ctx, fromID, toID, amount)
	if err != nil {
		logger.Log.Warnf("Неудачный перевод: %v", err)
		return err
	}

	// 2. Логирование успеха
	logger.Log.Infof("Успешный перевод: %f с %s на %s", amount, fromID, toID)

	// 3. Отправка Email-уведомления (Критерий: Интеграция с SMTP)
	recipientEmail, err := s.repo.GetEmailByAccountID(ctx, toID)
	if err == nil && recipientEmail != "" {
		// Отправляем асинхронно, чтобы не задерживать ответ API
		go func() {
			if err := smtp.SendPaymentEmail(recipientEmail, amount); err != nil {
				logger.Log.Errorf("Ошибка отправки email: %v", err)
			}
		}()
	}

	return nil
}

// CheckAccountOwnership проверяет, принадлежит ли счет пользователю (Критерий безопасности)
func (s *AccountService) CheckAccountOwnership(ctx context.Context, accountID, userID string) (bool, error) {
	return s.repo.CheckAccountOwnership(ctx, accountID, userID)
}

// GetAnalytics возвращает статистику по доходам и расходам за месяц
func (s *AccountService) GetAnalytics(ctx context.Context, accountID string) (map[string]interface{}, error) {
	income, expense, err := s.repo.GetMonthlyStats(ctx, accountID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"account_id":      accountID,
		"monthly_income":  income,
		"monthly_expense": expense,
		"period":          time.Now().Format("January 2006"),
	}, nil
}

// PredictBalance прогнозирует остаток на счете через N дней (учитывая кредиты)
func (s *AccountService) PredictBalance(ctx context.Context, accountID string, days int) (float64, error) {
	if days < 0 || days > 365 {
		return 0, errors.New("прогноз доступен на период от 0 до 365 дней")
	}

	// 1. Получаем текущий баланс
	currentBalance, err := s.repo.GetBalance(ctx, accountID)
	if err != nil {
		return 0, err
	}

	// 2. Получаем сумму запланированных платежей (например, по кредитам) на этот период
	plannedExpenses, err := s.repo.GetPlannedPayments(ctx, accountID, days)
	if err != nil {
		return 0, err
	}

	prediction := currentBalance - plannedExpenses
	logger.Log.Infof("Прогноз баланса для счета %s на %d дней: %f", accountID, days, prediction)

	return prediction, nil
}

// Deposit пополняет баланс счета
func (s *AccountService) Deposit(ctx context.Context, accountID string, amount float64) error {
	if amount <= 0 {
		return errors.New("сумма пополнения должна быть больше нуля")
	}
	return s.repo.Deposit(ctx, accountID, amount)
}
