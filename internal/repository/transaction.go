package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/alexey/rubank/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) CreateTx(tx *sql.Tx, t *models.Transaction) error {
	query := `INSERT INTO transactions (account_id, type, amount, description) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err := tx.QueryRow(query, t.AccountID, t.Type, t.Amount, t.Description).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepository) Create(t *models.Transaction) error {
	query := `INSERT INTO transactions (account_id, type, amount, description) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err := r.db.QueryRow(query, t.AccountID, t.Type, t.Amount, t.Description).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepository) ListByAccountID(accountID string, limit int) ([]models.Transaction, error) {
	query := `SELECT id, account_id, type, amount, description, created_at FROM transactions WHERE account_id = $1 ORDER BY created_at DESC LIMIT $2`
	rows, err := r.db.Query(query, accountID, limit)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Type, &t.Amount, &t.Description, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

func (r *TransactionRepository) SumByTypeAndPeriod(accountID, txType string, from, to time.Time) (float64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE account_id = $1 AND type = $2 AND created_at >= $3 AND created_at < $4`
	var sum float64
	err := r.db.QueryRow(query, accountID, txType, from, to).Scan(&sum)
	if err != nil {
		return 0, fmt.Errorf("sum transactions: %w", err)
	}
	return sum, nil
}

func (r *TransactionRepository) SumExpensesByPeriod(accountID string, from, to time.Time) (float64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE account_id = $1 AND type IN ('withdraw', 'transfer_out', 'payment', 'credit_payment') AND created_at >= $2 AND created_at < $3`
	var sum float64
	err := r.db.QueryRow(query, accountID, from, to).Scan(&sum)
	if err != nil {
		return 0, fmt.Errorf("sum expenses: %w", err)
	}
	return sum, nil
}

func (r *TransactionRepository) SumIncomeByPeriod(accountID string, from, to time.Time) (float64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE account_id = $1 AND type IN ('deposit', 'transfer_in') AND created_at >= $2 AND created_at < $3`
	var sum float64
	err := r.db.QueryRow(query, accountID, from, to).Scan(&sum)
	if err != nil {
		return 0, fmt.Errorf("sum income: %w", err)
	}
	return sum, nil
}
