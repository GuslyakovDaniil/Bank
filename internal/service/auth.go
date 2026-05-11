package service

import (
	"context"
	"errors"

	"bank-api/internal/models"
	"bank-api/internal/pkg/crypto"
	"bank-api/internal/pkg/jwt"
)

// UserRepository описывает методы, которые нам нужны от слоя базы данных
// Это позволяет сервису не зависеть от конкретной реализации БД
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
}

// AuthService реализует бизнес-логику аутентификации
type AuthService struct {
	repo UserRepository
}

// NewAuthService — конструктор для создания сервиса
func NewAuthService(repo UserRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

// Register — логика регистрации нового пользователя
func (s *AuthService) Register(ctx context.Context, user *models.User) error {
	// 1. Валидация входных данных (вызываем метод из моделей)
	if err := user.Validate(); err != nil {
		return err
	}

	// 2. Хеширование пароля (Критерий безопасности: bcrypt)
	hashedPassword, err := crypto.HashPassword(user.Password)
	if err != nil {
		return errors.New("ошибка при обработке пароля")
	}
	user.PasswordHash = hashedPassword

	// 3. Сохранение в базу данных через репозиторий
	// Здесь же сработает проверка уникальности email/username на уровне БД
	return s.repo.Create(ctx, user)
}

// Login — логика аутентификации пользователя
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	// 1. Поиск пользователя по Email
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("неверный email или пароль")
	}

	// 2. Сравнение хеша пароля с введенным паролем (bcrypt)
	if err := crypto.CheckPassword(password, user.PasswordHash); err != nil {
		return "", errors.New("неверный email или пароль")
	}

	// 3. Генерация JWT токена (Критерий: JWT на 24 часа)
	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return "", errors.New("ошибка генерации токена")
	}

	return token, nil
}
