package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/alexey/rubank/internal/models"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(account *models.Account) error {
	query := `INSERT INTO accounts (user_id, balance, currency) VALUES ($1, $2, $3) RETURNING id, created_at`
	err := r.db.QueryRow(query, account.UserID, account.Balance, account.Currency).Scan(&account.ID, &account.CreatedAt)
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

func (r *AccountRepository) GetByID(id string) (*models.Account, error) {
	account := &models.Account{}
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&account.ID, &account.UserID, &account.Balance, &account.Currency, &account.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}
	return account, nil
}

func (r *AccountRepository) GetByUserID(userID string) ([]models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (r *AccountRepository) UpdateBalanceTx(tx *sql.Tx, accountID string, delta float64) error {
	query := `UPDATE accounts SET balance = balance + $1 WHERE id = $2 AND balance + $1 >= 0 RETURNING balance`
	var newBalance float64
	err := tx.QueryRow(query, delta, accountID).Scan(&newBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrLowBalance
	}
	if err != nil {
		return fmt.Errorf("update balance: %w", err)
	}
	return nil
}

func (r *AccountRepository) GetByIDForUpdate(tx *sql.Tx, id string) (*models.Account, error) {
	account := &models.Account{}
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE id = $1 FOR UPDATE`
	err := tx.QueryRow(query, id).Scan(&account.ID, &account.UserID, &account.Balance, &account.Currency, &account.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account for update: %w", err)
	}
	return account, nil
}
