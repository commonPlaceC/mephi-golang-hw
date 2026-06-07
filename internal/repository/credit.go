package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/alexey/rubank/internal/models"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

func (r *CreditRepository) CreateTx(tx *sql.Tx, credit *models.Credit) error {
	query := `INSERT INTO credits (user_id, account_id, principal, rate, term_months, monthly_payment, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`
	err := tx.QueryRow(query, credit.UserID, credit.AccountID, credit.Principal, credit.Rate,
		credit.TermMonths, credit.MonthlyPayment, credit.Status).Scan(&credit.ID, &credit.CreatedAt)
	if err != nil {
		return fmt.Errorf("create credit: %w", err)
	}
	return nil
}

func (r *CreditRepository) GetByID(id string) (*models.Credit, error) {
	credit := &models.Credit{}
	query := `SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, status, created_at
		FROM credits WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&credit.ID, &credit.UserID, &credit.AccountID, &credit.Principal,
		&credit.Rate, &credit.TermMonths, &credit.MonthlyPayment, &credit.Status, &credit.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get credit: %w", err)
	}
	return credit, nil
}

func (r *CreditRepository) GetByUserID(userID string) ([]models.Credit, error) {
	query := `SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, status, created_at
		FROM credits WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("list credits: %w", err)
	}
	defer rows.Close()

	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.Rate,
			&c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan credit: %w", err)
		}
		credits = append(credits, c)
	}
	return credits, rows.Err()
}

func (r *CreditRepository) UpdateStatus(id, status string) error {
	_, err := r.db.Exec(`UPDATE credits SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return fmt.Errorf("update credit status: %w", err)
	}
	return nil
}

func (r *CreditRepository) SumActiveMonthlyPayments(userID string) (float64, int, error) {
	query := `SELECT COALESCE(SUM(monthly_payment), 0), COUNT(*) FROM credits WHERE user_id = $1 AND status = 'active'`
	var sum float64
	var count int
	err := r.db.QueryRow(query, userID).Scan(&sum, &count)
	if err != nil {
		return 0, 0, fmt.Errorf("sum active credits: %w", err)
	}
	return sum, count, nil
}
