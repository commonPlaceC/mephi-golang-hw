package service

import (
	"database/sql"
	"fmt"
	"math"
	"time"

	"github.com/alexey/rubank/internal/adapters/cbr"
	"github.com/alexey/rubank/internal/models"
	"github.com/alexey/rubank/internal/repository"
	"github.com/sirupsen/logrus"
)

type CreditService struct {
	db           *sql.DB
	credits      *repository.CreditRepository
	schedules    *repository.PaymentScheduleRepository
	accounts     *repository.AccountRepository
	cbr          *cbr.Client
}

func NewCreditService(
	db *sql.DB,
	credits *repository.CreditRepository,
	schedules *repository.PaymentScheduleRepository,
	accounts *repository.AccountRepository,
	cbrClient *cbr.Client,
) *CreditService {
	return &CreditService{
		db:        db,
		credits:   credits,
		schedules: schedules,
		accounts:  accounts,
		cbr:       cbrClient,
	}
}

func annuityPayment(principal, annualRate float64, termMonths int) float64 {
	monthlyRate := annualRate / 100 / 12
	if monthlyRate == 0 {
		return principal / float64(termMonths)
	}
	pow := math.Pow(1+monthlyRate, float64(termMonths))
	return principal * monthlyRate * pow / (pow - 1)
}

func (s *CreditService) Create(userID string, req *models.CreateCreditRequest) (*models.Credit, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	account, err := s.accounts.GetByID(req.AccountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, models.ErrForbidden
	}

	rate, err := s.cbr.FetchRateWithMargin()
	if err != nil {
		return nil, fmt.Errorf("get key rate: %w", err)
	}

	monthlyPayment := annuityPayment(req.Principal, rate, req.TermMonths)
	monthlyPayment = math.Round(monthlyPayment*100) / 100

	credit := &models.Credit{
		UserID:         userID,
		AccountID:      req.AccountID,
		Principal:      req.Principal,
		Rate:           rate,
		TermMonths:     req.TermMonths,
		MonthlyPayment: monthlyPayment,
		Status:         "active",
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if err = s.credits.CreateTx(tx, credit); err != nil {
		return nil, err
	}

	schedules := make([]models.PaymentSchedule, req.TermMonths)
	now := time.Now()
	for i := 0; i < req.TermMonths; i++ {
		schedules[i] = models.PaymentSchedule{
			CreditID: credit.ID,
			DueDate:  now.AddDate(0, i+1, 0),
			Amount:   monthlyPayment,
			Status:   "pending",
		}
	}
	if err = s.schedules.CreateBatchTx(tx, schedules); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	logrus.WithFields(logrus.Fields{"user_id": userID, "credit_id": credit.ID, "rate": rate}).Info("credit created")
	return credit, nil
}

func (s *CreditService) List(userID string) ([]models.Credit, error) {
	return s.credits.GetByUserID(userID)
}

func (s *CreditService) GetSchedule(userID, creditID string) ([]models.PaymentSchedule, error) {
	credit, err := s.credits.GetByID(creditID)
	if err != nil {
		return nil, err
	}
	if credit.UserID != userID {
		return nil, models.ErrForbidden
	}
	return s.schedules.GetByCreditID(creditID)
}

func (s *CreditService) FetchRateWithMargin() (float64, error) {
	return s.cbr.FetchRateWithMargin()
}
