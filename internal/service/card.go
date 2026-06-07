package service

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/alexey/rubank/internal/security"
	"github.com/alexey/rubank/internal/models"
	"github.com/alexey/rubank/internal/repository"
	"github.com/sirupsen/logrus"
)

type CardService struct {
	cards      *repository.CardRepository
	accounts   *repository.AccountRepository
	transfer   *repository.LedgerRepository
	pgp        *security.CardCipher
	hmacSecret []byte
}

func NewCardService(
	cards *repository.CardRepository,
	accounts *repository.AccountRepository,
	transfer *repository.LedgerRepository,
	pgp *security.CardCipher,
	hmacSecret string,
) *CardService {
	return &CardService{
		cards:      cards,
		accounts:   accounts,
		transfer:   transfer,
		pgp:        pgp,
		hmacSecret: []byte(hmacSecret),
	}
}

func generateLuhnNumber() string {
	digits := make([]int, 15)
	for i := range digits {
		digits[i] = rand.Intn(10)
	}
	sum := 0
	for i, d := range digits {
		if i%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	checkDigit := (10 - sum%10) % 10
	digits = append(digits, checkDigit)

	var num string
	for _, d := range digits {
		num += strconv.Itoa(d)
	}
	return num
}

func isValidLuhn(number string) bool {
	sum := 0
	alt := false
	for i := len(number) - 1; i >= 0; i-- {
		d, err := strconv.Atoi(string(number[i]))
		if err != nil {
			return false
		}
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func (s *CardService) CreateVirtual(userID string, req *models.CreateCardRequest) (*models.CardView, error) {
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

	number := generateLuhnNumber()
	if !isValidLuhn(number) {
		return nil, fmt.Errorf("generated invalid card number")
	}

	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")
	cvv := fmt.Sprintf("%03d", rand.Intn(1000))

	encNumber, err := s.pgp.Encrypt(number)
	if err != nil {
		return nil, err
	}
	encExpiry, err := s.pgp.Encrypt(expiry)
	if err != nil {
		return nil, err
	}
	cvvHash, err := security.HashCVV(cvv)
	if err != nil {
		return nil, err
	}

	hmacData := number + "|" + expiry
	hmacSig := security.ComputeHMAC(hmacData, s.hmacSecret)

	card := &models.Card{
		UserID:          userID,
		AccountID:       req.AccountID,
		EncryptedNumber: encNumber,
		EncryptedExpiry: encExpiry,
		CVVHash:         cvvHash,
		HMACSignature:   hmacSig,
	}
	if err = s.cards.Create(card); err != nil {
		return nil, err
	}

	logrus.WithFields(logrus.Fields{"user_id": userID, "card_id": card.ID}).Info("card issued")
	return &models.CardView{
		ID:        card.ID,
		AccountID: card.AccountID,
		Number:    number,
		Expiry:    expiry,
		CVV:       cvv,
		Masked:    maskNumber(number),
	}, nil
}

func (s *CardService) List(userID string) ([]models.CardView, error) {
	cards, err := s.cards.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	var views []models.CardView
	for _, c := range cards {
		number, err := s.decryptCardData(&c)
		if err != nil {
			return nil, err
		}
		views = append(views, models.CardView{
			ID:        c.ID,
			AccountID: c.AccountID,
			Masked:    maskNumber(number),
		})
	}
	return views, nil
}

func (s *CardService) Get(userID, cardID string) (*models.CardView, error) {
	card, err := s.cards.GetByID(cardID)
	if err != nil {
		return nil, err
	}
	if card.UserID != userID {
		return nil, models.ErrForbidden
	}

	number, err := s.decryptCardData(card)
	if err != nil {
		return nil, err
	}
	expiry, err := s.pgp.Decrypt(card.EncryptedExpiry)
	if err != nil {
		return nil, err
	}

	return &models.CardView{
		ID:        card.ID,
		AccountID: card.AccountID,
		Number:    number,
		Expiry:    expiry,
		Masked:    maskNumber(number),
	}, nil
}

func (s *CardService) Pay(userID, cardID string, req *models.PayCardRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	card, err := s.cards.GetByID(cardID)
	if err != nil {
		return err
	}
	if card.UserID != userID {
		return models.ErrForbidden
	}

	if err = security.CheckCVV(card.CVVHash, req.CVV); err != nil {
		return fmt.Errorf("%w: invalid cvv", models.ErrForbidden)
	}

	desc := req.Description
	if desc == "" {
		desc = "Card payment"
	}
	return s.transfer.Payment(card.AccountID, req.Amount, desc)
}

func (s *CardService) decryptCardData(card *models.Card) (string, error) {
	number, err := s.pgp.Decrypt(card.EncryptedNumber)
	if err != nil {
		return "", err
	}
	expiry, err := s.pgp.Decrypt(card.EncryptedExpiry)
	if err != nil {
		return "", err
	}
	hmacData := number + "|" + expiry
	if !security.VerifyHMAC(hmacData, card.HMACSignature, s.hmacSecret) {
		return "", fmt.Errorf("card data integrity check failed")
	}
	return number, nil
}

func maskNumber(number string) string {
	if len(number) < 4 {
		return "****"
	}
	return "**** **** **** " + number[len(number)-4:]
}
