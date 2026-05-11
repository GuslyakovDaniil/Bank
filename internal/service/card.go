package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"bank-api/internal/pkg/crypto"
	"bank-api/internal/pkg/logger"
)

// CardRepository описывает взаимодействие с базой данных для карт
type CardRepository interface {
	CreateCard(ctx context.Context, accountID, cardNumber, hmacNumber, expDate, cvvHash string) error
	GetCardsByAccount(ctx context.Context, accountID string) ([]map[string]interface{}, error)
}

type CardService struct {
	cardRepo CardRepository
	accRepo  AccountRepository
}

func NewCardService(cardRepo CardRepository, accRepo AccountRepository) *CardService {
	return &CardService{
		cardRepo: cardRepo,
		accRepo:  accRepo,
	}
}

// CreateCard — основная бизнес-логика выпуска карты
func (s *CardService) CreateCard(ctx context.Context, accountID, userID string) (map[string]string, error) {
	// 1. Проверка прав: принадлежит ли счет пользователю
	isOwner, err := s.accRepo.CheckAccountOwnership(ctx, accountID, userID)
	if err != nil || !isOwner {
		logger.Log.Warnf("Попытка выпуска карты на чужой счет: user %s, account %s", userID, accountID)
		return nil, errors.New("у вас нет прав для создания карты на этот счет")
	}

	// 2. Генерация номера карты по алгоритму Луна
	cardNumber := generateLuhnNumber()

	// 3. Генерация срока действия (на 5 лет вперед)
	expDate := time.Now().AddDate(5, 0, 0).Format("01/06")

	// 4. Генерация и хеширование CVV (Критерий: bcrypt)
	cvvRaw := generateRandomCVV()
	cvvHash, err := crypto.HashCVV(cvvRaw)
	if err != nil {
		return nil, err
	}

	// 5. Вычисление HMAC для номера карты (Критерий: HMAC-SHA256)
	// Используется для поиска карты в БД без расшифровки всех записей
	hmacNumber := crypto.ComputeHMAC(cardNumber, "SECRET_HMAC_KEY")

	// 6. Сохранение в БД (Шифрование PGP происходит на уровне SQL-запроса в репозитории)
	err = s.cardRepo.CreateCard(ctx, accountID, cardNumber, hmacNumber, expDate, cvvHash)
	if err != nil {
		logger.Log.Errorf("Ошибка сохранения карты в БД: %v", err)
		return nil, err
	}

	logger.Log.Infof("Выпущена новая карта для счета %s", accountID)

	// Возвращаем данные владельцу (только один раз при создании)
	return map[string]string{
		"number":   cardNumber,
		"exp_date": expDate,
		"cvv":      cvvRaw,
	}, nil
}

// generateLuhnNumber генерирует валидный 16-значный номер карты
func generateLuhnNumber() string {
	// BIN банка (6 цифр)
	res := "400000"

	// Генерируем следующие 9 цифр случайно
	for i := 0; i < 9; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		res += n.String()
	}

	// Вычисляем контрольную цифру (16-ю)
	sum := 0
	for i := 0; i < len(res); i++ {
		digit, _ := strconv.Atoi(string(res[i]))
		if i%2 == 0 { // Удвоение каждой четной позиции (0, 2, 4...)
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}

	checkDigit := (10 - (sum % 10)) % 10
	return res + strconv.Itoa(checkDigit)
}

// generateRandomCVV создает случайную строку из 3 цифр
func generateRandomCVV() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(900))
	return fmt.Sprintf("%03d", n.Int64()+100)
}

// GetUserCards возвращает список карт для счета (с расшифровкой номера через репозиторий)
func (s *CardService) GetUserCards(ctx context.Context, accountID, userID string) ([]map[string]interface{}, error) {
	isOwner, err := s.accRepo.CheckAccountOwnership(ctx, accountID, userID)
	if err != nil || !isOwner {
		return nil, errors.New("forbidden")
	}

	return s.cardRepo.GetCardsByAccount(ctx, accountID)
}
