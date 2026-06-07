package service

import (
	"time"

	"github.com/alexey/rubank/internal/models"
	"github.com/alexey/rubank/internal/repository"
)

type AnalyticsService struct {
	accounts  *repository.AccountRepository
	txRepo    *repository.TransactionRepository
	credits   *repository.CreditRepository
	schedules *repository.PaymentScheduleRepository
}

func NewAnalyticsService(
	accounts *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	credits *repository.CreditRepository,
	schedules *repository.PaymentScheduleRepository,
) *AnalyticsService {
	return &AnalyticsService{
		accounts:  accounts,
		txRepo:    txRepo,
		credits:   credits,
		schedules: schedules,
	}
}

func (s *AnalyticsService) GetAnalytics(userID string, month, year int) (*models.AnalyticsResponse, error) {
	if month < 1 || month > 12 {
		month = int(time.Now().Month())
	}
	if year < 2000 {
		year = time.Now().Year()
	}

	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0)

	accounts, err := s.accounts.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	var totalIncome, totalExpense float64
	for _, acc := range accounts {
		income, err := s.txRepo.SumIncomeByPeriod(acc.ID, from, to)
		if err != nil {
			return nil, err
		}
		expense, err := s.txRepo.SumExpensesByPeriod(acc.ID, from, to)
		if err != nil {
			return nil, err
		}
		totalIncome += income
		totalExpense += expense
	}

	monthlyPayments, activeCredits, err := s.credits.SumActiveMonthlyPayments(userID)
	if err != nil {
		return nil, err
	}

	var totalBalance float64
	for _, acc := range accounts {
		totalBalance += acc.Balance
	}

	creditLoad := 0.0
	if totalBalance > 0 {
		creditLoad = monthlyPayments / totalBalance * 100
	}

	return &models.AnalyticsResponse{
		Month:           month,
		Year:            year,
		TotalIncome:     totalIncome,
		TotalExpense:    totalExpense,
		CreditLoad:      creditLoad,
		ActiveCredits:   activeCredits,
		MonthlyPayments: monthlyPayments,
	}, nil
}

func (s *AnalyticsService) PredictBalance(userID, accountID string, days int) (*models.BalancePredictResponse, error) {
	if err := models.ValidateForecastDays(days); err != nil {
		return nil, err
	}

	account, err := s.accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, models.ErrForbidden
	}

	until := time.Now().AddDate(0, 0, days)
	schedules, err := s.schedules.GetPendingByAccountID(accountID, until)
	if err != nil {
		return nil, err
	}

	forecast := make([]models.BalancePredictDay, days+1)
	balance := account.Balance
	now := time.Now()

	scheduleByDay := make(map[string]float64)
	for _, sch := range schedules {
		key := sch.DueDate.Format("2006-01-02")
		scheduleByDay[key] += sch.Amount + sch.PenaltyAmount
	}

	for d := 0; d <= days; d++ {
		date := now.AddDate(0, 0, d)
		key := date.Format("2006-01-02")
		if deduction, ok := scheduleByDay[key]; ok {
			balance -= deduction
			if balance < 0 {
				balance = 0
			}
		}
		forecast[d] = models.BalancePredictDay{
			Date:    key,
			Balance: balance,
		}
	}

	return &models.BalancePredictResponse{
		AccountID: accountID,
		Days:      days,
		Forecast:  forecast,
	}, nil
}
