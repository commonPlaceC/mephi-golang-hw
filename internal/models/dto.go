package models

type RegisterRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type AmountRequest struct {
	Amount float64 `json:"amount"`
}

type TransferRequest struct {
	FromAccountID string  `json:"from_account_id"`
	ToAccountID   string  `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

type CreateCardRequest struct {
	AccountID string `json:"account_id"`
}

type PayCardRequest struct {
	Amount      float64 `json:"amount"`
	CVV         string  `json:"cvv"`
	Description string  `json:"description"`
}

type CreateCreditRequest struct {
	AccountID  string  `json:"account_id"`
	Principal  float64 `json:"principal"`
	TermMonths int     `json:"term_months"`
}

type AnalyticsResponse struct {
	Month           int     `json:"month"`
	Year            int     `json:"year"`
	TotalIncome     float64 `json:"total_income"`
	TotalExpense    float64 `json:"total_expense"`
	CreditLoad      float64 `json:"credit_load"`
	ActiveCredits   int     `json:"active_credits"`
	MonthlyPayments float64 `json:"monthly_credit_payments"`
}

type BalancePredictDay struct {
	Date    string  `json:"date"`
	Balance float64 `json:"balance"`
}

type BalancePredictResponse struct {
	AccountID string              `json:"account_id"`
	Days      int                 `json:"days"`
	Forecast  []BalancePredictDay `json:"forecast"`
}
