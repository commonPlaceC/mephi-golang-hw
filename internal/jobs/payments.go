package jobs

import (
	"time"

	"github.com/alexey/rubank/internal/adapters/mailer"
	"github.com/alexey/rubank/internal/repository"
	"github.com/sirupsen/logrus"
)

type CreditPaymentJob struct {
	ledger    *repository.LedgerRepository
	schedules *repository.PaymentScheduleRepository
	mailer    *mailer.Client
	interval  time.Duration
}

func NewCreditPaymentJob(
	ledger *repository.LedgerRepository,
	schedules *repository.PaymentScheduleRepository,
	mailerClient *mailer.Client,
) *CreditPaymentJob {
	return &CreditPaymentJob{
		ledger:    ledger,
		schedules: schedules,
		mailer:    mailerClient,
		interval:  12 * time.Hour,
	}
}

func (j *CreditPaymentJob) Run(stopCh <-chan struct{}) {
	ticker := time.NewTicker(j.interval)
	defer ticker.Stop()

	logrus.Info("credit payment job started")
	j.tick()

	for {
		select {
		case <-ticker.C:
			j.tick()
		case <-stopCh:
			logrus.Info("credit payment job stopped")
			return
		}
	}
}

func (j *CreditPaymentJob) tick() {
	schedules, err := j.schedules.GetDuePayments()
	if err != nil {
		logrus.WithError(err).Error("failed to fetch due payments")
		return
	}

	for _, item := range schedules {
		paid, email, amount, err := j.ledger.ProcessCreditPayment(item.ID)
		if err != nil {
			logrus.WithError(err).WithField("schedule_id", item.ID).Error("payment processing failed")
			continue
		}
		if paid {
			logrus.WithFields(logrus.Fields{"schedule_id": item.ID, "amount": amount}).Info("installment charged")
			if err = j.mailer.SendPaymentNotification(email, amount); err != nil {
				logrus.WithError(err).Warn("notification email failed")
			}
		} else {
			logrus.WithField("schedule_id", item.ID).Warn("installment overdue, penalty recorded")
		}
	}
}
