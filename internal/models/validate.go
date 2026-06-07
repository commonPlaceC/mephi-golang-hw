package models

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

var (
	ErrInvalidInput = errors.New("validation error")
	ErrNotFound     = errors.New("not found")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrLowBalance   = errors.New("insufficient funds")
	usernameRegex   = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)
)

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("%w: email is required", ErrInvalidInput)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("%w: invalid email format", ErrInvalidInput)
	}
	return nil
}

func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	if !usernameRegex.MatchString(username) {
		return fmt.Errorf("%w: username must be 3-30 alphanumeric characters or underscore", ErrInvalidInput)
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	return nil
}

func (r *RegisterRequest) Validate() error {
	if err := ValidateEmail(r.Email); err != nil {
		return err
	}
	if err := ValidateUsername(r.Username); err != nil {
		return err
	}
	return ValidatePassword(r.Password)
}

func (r *LoginRequest) Validate() error {
	if err := ValidateEmail(r.Email); err != nil {
		return err
	}
	if r.Password == "" {
		return fmt.Errorf("%w: password is required", ErrInvalidInput)
	}
	return nil
}

func ValidateAmount(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("%w: amount must be positive", ErrInvalidInput)
	}
	return nil
}

func (r *AmountRequest) Validate() error {
	return ValidateAmount(r.Amount)
}

func (r *TransferRequest) Validate() error {
	if r.FromAccountID == "" || r.ToAccountID == "" {
		return fmt.Errorf("%w: account ids are required", ErrInvalidInput)
	}
	if r.FromAccountID == r.ToAccountID {
		return fmt.Errorf("%w: cannot transfer to the same account", ErrInvalidInput)
	}
	return ValidateAmount(r.Amount)
}

func (r *CreateCardRequest) Validate() error {
	if r.AccountID == "" {
		return fmt.Errorf("%w: account_id is required", ErrInvalidInput)
	}
	return nil
}

func (r *PayCardRequest) Validate() error {
	if err := ValidateAmount(r.Amount); err != nil {
		return err
	}
	if len(r.CVV) != 3 {
		return fmt.Errorf("%w: cvv must be 3 digits", ErrInvalidInput)
	}
	return nil
}

func (r *CreateCreditRequest) Validate() error {
	if r.AccountID == "" {
		return fmt.Errorf("%w: account_id is required", ErrInvalidInput)
	}
	if err := ValidateAmount(r.Principal); err != nil {
		return err
	}
	if r.TermMonths < 1 || r.TermMonths > 360 {
		return fmt.Errorf("%w: term_months must be between 1 and 360", ErrInvalidInput)
	}
	return nil
}

func ValidateForecastDays(days int) error {
	if days < 1 || days > 365 {
		return fmt.Errorf("%w: days must be between 1 and 365", ErrInvalidInput)
	}
	return nil
}
