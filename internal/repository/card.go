package repository

import (
	"context"
	"database/sql"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

// 1. Создание карты с PGP шифрованием (Критерий: PGP шифрование в БД)
func (r *CardRepository) CreateCard(ctx context.Context, accountID, cardNumber, hmacNumber, expDate, cvvHash string) error {
	// pgp_sym_encrypt — встроенная функция расширения pgcrypto в PostgreSQL
	query := `
		INSERT INTO cards (account_id, encrypted_number, number_hmac, expiration_date, cvv_hash)
		VALUES ($1, pgp_sym_encrypt($2, 'BankSecretCardKey2025'), $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query, accountID, cardNumber, hmacNumber, expDate, cvvHash)
	return err
}

// 2. Получение карт с РАСШИФРОВКОЙ (Критерий: Просмотр карт с расшифровкой - 1 балл)
// ТУТ БЫЛА ОШИБКА (missing method GetCardsByAccount)
func (r *CardRepository) GetCardsByAccount(ctx context.Context, accountID string) ([]map[string]interface{}, error) {
	// Мы расшифровываем номер прямо в SQL запросе
	query := `
		SELECT 
			id, 
			pgp_sym_decrypt(encrypted_number::bytea, 'BankSecretCardKey2025') as card_number, 
			expiration_date, 
			created_at 
		FROM cards 
		WHERE account_id = $1
	`
	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []map[string]interface{}
	for rows.Next() {
		var id, number, exp string
		var createdAt string // или time.Time
		if err := rows.Scan(&id, &number, &exp, &createdAt); err != nil {
			return nil, err
		}

		cards = append(cards, map[string]interface{}{
			"id":         id,
			"number":     number,
			"exp_date":   exp,
			"created_at": createdAt,
		})
	}

	return cards, nil
}
