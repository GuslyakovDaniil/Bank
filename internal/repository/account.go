package repository

import (
	"context"
	"database/sql"
	"errors"
)

type AccountRepositoryImpl struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepositoryImpl {
	return &AccountRepositoryImpl{db: db}
}

func (r *AccountRepositoryImpl) CreateAccount(ctx context.Context, userID string) (string, error) {
	var id string
	query := `INSERT INTO accounts (user_id, balance) VALUES ($1, 0) RETURNING id`
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&id)
	return id, err
}

func (r *AccountRepositoryImpl) GetBalance(ctx context.Context, accountID string) (float64, error) {
	var balance float64
	query := `SELECT balance FROM accounts WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, accountID).Scan(&balance)
	return balance, err
}

func (r *AccountRepositoryImpl) Deposit(ctx context.Context, accountID string, amount float64) error {
	query := `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, amount, accountID)
	return err
}

// TransferFunds выполняет перевод через транзакцию (Критерий: Управление транзакциями)
func (r *AccountRepositoryImpl) TransferFunds(ctx context.Context, fromID, toID string, amount float64) error {
	return ExecTx(ctx, r.db, func(tx *sql.Tx) error {
		// 1. Проверяем баланс и списываем (PostgreSQL сам проверит balance >= 0 если добавить CONSTRAINT)
		res, err := tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1", amount, fromID)
		if err != nil {
			return err
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			return errors.New("insufficient funds or account not found")
		}

		// 2. Начисляем второму
		_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toID)
		return err
	})
}

func (r *AccountRepositoryImpl) GetEmailByAccountID(ctx context.Context, accountID string) (string, error) {
	var email string
	query := `SELECT u.email FROM users u JOIN accounts a ON u.id = a.user_id WHERE a.id = $1`
	err := r.db.QueryRowContext(ctx, query, accountID).Scan(&email)
	return email, err
}

func (r *AccountRepositoryImpl) CheckAccountOwnership(ctx context.Context, accountID, userID string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM accounts WHERE id = $1 AND user_id = $2)`
	err := r.db.QueryRowContext(ctx, query, accountID, userID).Scan(&exists)
	return exists, err
}

func (r *AccountRepositoryImpl) GetMonthlyStats(ctx context.Context, accountID string) (float64, float64, error) {
	var income, expense sql.NullFloat64
	// Считаем сумму всех зачислений и списаний за текущий месяц
	query := `
		SELECT 
			SUM(CASE WHEN to_account_id = $1 THEN amount ELSE 0 END) as income,
			SUM(CASE WHEN from_account_id = $1 THEN amount ELSE 0 END) as expense
		FROM transactions 
		WHERE (from_account_id = $1 OR to_account_id = $1)
		AND created_at >= date_trunc('month', now())`

	err := r.db.QueryRowContext(ctx, query, accountID).Scan(&income, &expense)
	return income.Float64, expense.Float64, err
}

func (r *AccountRepositoryImpl) GetPlannedPayments(ctx context.Context, accountID string, days int) (float64, error) {
	var total sql.NullFloat64
	// Ищем все неоплаченные кредитные платежи на ближайшие N дней
	query := `
		SELECT SUM(ps.amount) 
		FROM payment_schedules ps
		JOIN credits c ON ps.credit_id = c.id
		WHERE c.account_id = $1 
		AND ps.is_paid = false 
		AND ps.payment_date <= NOW() + ($2 || ' days')::interval`

	err := r.db.QueryRowContext(ctx, query, accountID, days).Scan(&total)
	return total.Float64, err
}
