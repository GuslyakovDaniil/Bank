package repository

import (
	"context"
	"database/sql"
	"time"
)

type CreditRepositoryImpl struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepositoryImpl {
	return &CreditRepositoryImpl{db: db}
}

// CreateCredit сохраняет кредит и сразу создает график платежей в одной транзакции
func (r *CreditRepositoryImpl) CreateCredit(ctx context.Context, accountID string, amount, rate float64, months int, monthlyPayment float64) (string, error) {
	var creditID string
	err := ExecTx(ctx, r.db, func(tx *sql.Tx) error {
		// 1. Создаем запись о кредите
		query := `INSERT INTO credits (account_id, amount, interest_rate, term_months) VALUES ($1, $2, $3, $4) RETURNING id`
		if err := tx.QueryRowContext(ctx, query, accountID, amount, rate, months).Scan(&creditID); err != nil {
			return err
		}

		// 2. Генерируем график платежей (на N месяцев вперед)
		for i := 1; i <= months; i++ {
			paymentDate := time.Now().AddDate(0, i, 0)
			querySched := `INSERT INTO payment_schedules (credit_id, payment_date, amount) VALUES ($1, $2, $3)`
			if _, err := tx.ExecContext(ctx, querySched, creditID, paymentDate, monthlyPayment); err != nil {
				return err
			}
		}

		// 3. Сразу зачисляем кредитные деньги на счет пользователя
		_, err := tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, accountID)
		return err
	})
	return creditID, err
}

func (r *CreditRepositoryImpl) ApplyPenalties(ctx context.Context) error {
	// Логика шедулера: найти все просроченные и неоплаченные платежи и добавить +10%
	query := `
		UPDATE payment_schedules 
		SET amount = amount * 1.1, penalty_applied = true 
		WHERE payment_date < NOW() AND is_paid = false AND penalty_applied = false`
	_, err := r.db.ExecContext(ctx, query)
	return err
}
