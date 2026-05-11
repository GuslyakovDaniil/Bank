package service

import (
	"bank-api/internal/pkg/cbr"
	"bank-api/internal/pkg/logger"
	"context"
	"errors" // Добавлено для обработки ошибок
	"math"
)

// CreditRepository — ОБЯЗАТЕЛЬНО объявляем интерфейс здесь
type CreditRepository interface {
	CreateCredit(ctx context.Context, accountID string, amount, rate float64, months int, monthlyPayment float64) (string, error)
	ApplyPenalties(ctx context.Context) error
}

type CreditService struct {
	repo    CreditRepository
	accRepo AccountRepository // Используем интерфейс из account.go
}

// Конструктор теперь принимает два репозитория
func NewCreditService(repo CreditRepository, accRepo AccountRepository) *CreditService {
	return &CreditService{
		repo:    repo,
		accRepo: accRepo,
	}
}

func (s *CreditService) IssueCredit(ctx context.Context, accountID, userID string, amount float64, months int) (string, error) {
	// 1. Проверка прав (Критерий безопасности)
	isOwner, err := s.accRepo.CheckAccountOwnership(ctx, accountID, userID)
	if err != nil || !isOwner {
		logger.Log.Warnf("Пользователь %s пытался оформить кредит на чужой счет %s", userID, accountID)
		return "", errors.New("у вас нет прав на выполнение этой операции") // Исправлено (вместо math.ErrMod)
	}

	// 2. Получаем ставку ЦБ РФ (Критерий: Интеграция с ЦБ РФ)
	baseRate, err := cbr.GetCentralBankRate()
	if err != nil {
		logger.Log.Warn("Не удалось получить ставку ЦБ, используем дефолтную 20%")
		baseRate = 20.0
	}

	// 3. Расчет аннуитетного платежа (Критерий: Аннуитет)
	// Формула: P = S * (r * (1+r)^n) / ((1+r)^n - 1)
	monthlyRate := baseRate / 12 / 100
	pow := math.Pow(1+monthlyRate, float64(months))
	monthlyPayment := amount * (monthlyRate * pow) / (pow - 1)
	monthlyPayment = math.Round(monthlyPayment*100) / 100 // Округляем до копеек

	// 4. Сохраняем в БД через репозиторий
	return s.repo.CreateCredit(ctx, accountID, amount, baseRate, months, monthlyPayment)
}
