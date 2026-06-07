package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/alexey/rubank/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(card *models.Card) error {
	query := `INSERT INTO cards (user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, hmac_signature)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`
	err := r.db.QueryRow(query, card.UserID, card.AccountID, card.EncryptedNumber, card.EncryptedExpiry,
		card.CVVHash, card.HMACSignature).Scan(&card.ID, &card.CreatedAt)
	if err != nil {
		return fmt.Errorf("create card: %w", err)
	}
	return nil
}

func (r *CardRepository) GetByID(id string) (*models.Card, error) {
	card := &models.Card{}
	query := `SELECT id, user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, hmac_signature, created_at
		FROM cards WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&card.ID, &card.UserID, &card.AccountID, &card.EncryptedNumber,
		&card.EncryptedExpiry, &card.CVVHash, &card.HMACSignature, &card.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get card: %w", err)
	}
	return card, nil
}

func (r *CardRepository) GetByUserID(userID string) ([]models.Card, error) {
	query := `SELECT id, user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, hmac_signature, created_at
		FROM cards WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.EncryptedNumber, &c.EncryptedExpiry,
			&c.CVVHash, &c.HMACSignature, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}
