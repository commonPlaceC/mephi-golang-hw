package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/alexey/rubank/internal/models"
)

type PaymentScheduleRepository struct {
	db *sql.DB
}

func NewPaymentScheduleRepository(db *sql.DB) *PaymentScheduleRepository {
	return &PaymentScheduleRepository{db: db}
}

func (r *PaymentScheduleRepository) CreateBatchTx(tx *sql.Tx, schedules []models.PaymentSchedule) error {
	query := `INSERT INTO payment_schedules (credit_id, due_date, amount, status) VALUES ($1, $2, $3, $4) RETURNING id`
	for i := range schedules {
		err := tx.QueryRow(query, schedules[i].CreditID, schedules[i].DueDate, schedules[i].Amount, schedules[i].Status).
			Scan(&schedules[i].ID)
		if err != nil {
			return fmt.Errorf("create payment schedule: %w", err)
		}
	}
	return nil
}

func (r *PaymentScheduleRepository) GetByCreditID(creditID string) ([]models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount, status, penalty_amount FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`
	rows, err := r.db.Query(query, creditID)
	if err != nil {
		return nil, fmt.Errorf("list payment schedules: %w", err)
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Status, &s.PenaltyAmount); err != nil {
			return nil, fmt.Errorf("scan payment schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *PaymentScheduleRepository) GetDuePayments() ([]models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount, status, penalty_amount FROM payment_schedules
		WHERE status = 'pending' AND due_date <= $1 ORDER BY due_date`
	rows, err := r.db.Query(query, time.Now())
	if err != nil {
		return nil, fmt.Errorf("get due payments: %w", err)
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Status, &s.PenaltyAmount); err != nil {
			return nil, fmt.Errorf("scan due payment: %w", err)
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *PaymentScheduleRepository) GetByIDForUpdate(tx *sql.Tx, id string) (*models.PaymentSchedule, error) {
	s := &models.PaymentSchedule{}
	query := `SELECT id, credit_id, due_date, amount, status, penalty_amount FROM payment_schedules WHERE id = $1 FOR UPDATE`
	err := tx.QueryRow(query, id).Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Status, &s.PenaltyAmount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get payment schedule: %w", err)
	}
	return s, nil
}

func (r *PaymentScheduleRepository) MarkPaidTx(tx *sql.Tx, id string) error {
	_, err := tx.Exec(`UPDATE payment_schedules SET status = 'paid' WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("mark paid: %w", err)
	}
	return nil
}

func (r *PaymentScheduleRepository) MarkOverdueTx(tx *sql.Tx, id string, penalty float64) error {
	_, err := tx.Exec(`UPDATE payment_schedules SET status = 'overdue', penalty_amount = $1 WHERE id = $2`, penalty, id)
	if err != nil {
		return fmt.Errorf("mark overdue: %w", err)
	}
	return nil
}

func (r *PaymentScheduleRepository) GetPendingByAccountID(accountID string, until time.Time) ([]models.PaymentSchedule, error) {
	query := `SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.status, ps.penalty_amount
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE c.account_id = $1 AND ps.status IN ('pending', 'overdue') AND ps.due_date <= $2
		ORDER BY ps.due_date`
	rows, err := r.db.Query(query, accountID, until)
	if err != nil {
		return nil, fmt.Errorf("get pending by account: %w", err)
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Status, &s.PenaltyAmount); err != nil {
			return nil, fmt.Errorf("scan pending schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}
