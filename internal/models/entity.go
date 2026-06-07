package models

import "time"

type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Account struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Balance   float64   `json:"balance" db:"balance"`
	Currency  string    `json:"currency" db:"currency"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Card struct {
	ID              string    `json:"id" db:"id"`
	UserID          string    `json:"user_id" db:"user_id"`
	AccountID       string    `json:"account_id" db:"account_id"`
	EncryptedNumber string    `json:"-" db:"encrypted_number"`
	EncryptedExpiry string    `json:"-" db:"encrypted_expiry"`
	CVVHash         string    `json:"-" db:"cvv_hash"`
	HMACSignature   string    `json:"-" db:"hmac_signature"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type CardView struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id"`
	Number    string `json:"number,omitempty"`
	Expiry    string `json:"expiry,omitempty"`
	CVV       string `json:"cvv,omitempty"`
	Masked    string `json:"masked_number,omitempty"`
}

type Transaction struct {
	ID          string    `json:"id" db:"id"`
	AccountID   string    `json:"account_id" db:"account_id"`
	Type        string    `json:"type" db:"type"`
	Amount      float64   `json:"amount" db:"amount"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Credit struct {
	ID             string    `json:"id" db:"id"`
	UserID         string    `json:"user_id" db:"user_id"`
	AccountID      string    `json:"account_id" db:"account_id"`
	Principal      float64   `json:"principal" db:"principal"`
	Rate           float64   `json:"rate" db:"rate"`
	TermMonths     int       `json:"term_months" db:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment" db:"monthly_payment"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type PaymentSchedule struct {
	ID            string    `json:"id" db:"id"`
	CreditID      string    `json:"credit_id" db:"credit_id"`
	DueDate       time.Time `json:"due_date" db:"due_date"`
	Amount        float64   `json:"amount" db:"amount"`
	Status        string    `json:"status" db:"status"`
	PenaltyAmount float64   `json:"penalty_amount" db:"penalty_amount"`
}
