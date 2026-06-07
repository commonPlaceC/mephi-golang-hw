package handler

import "github.com/alexey/rubank/internal/models"

type FailResponse struct {
	Message string `json:"message" example:"validation error"`
}

type UserPayload struct {
	Payload models.User `json:"payload"`
}

type LoginPayload struct {
	Payload models.LoginResponse `json:"payload"`
}

type AccountPayload struct {
	Payload models.Account `json:"payload"`
}

type AccountsPayload struct {
	Payload []models.Account `json:"payload"`
}

type TextPayload struct {
	Payload string `json:"payload" example:"deposit successful"`
}

type CardPayload struct {
	Payload models.CardView `json:"payload"`
}

type CardsPayload struct {
	Payload []models.CardView `json:"payload"`
}

type CreditPayload struct {
	Payload models.Credit `json:"payload"`
}

type CreditsPayload struct {
	Payload []models.Credit `json:"payload"`
}

type SchedulesPayload struct {
	Payload []models.PaymentSchedule `json:"payload"`
}

type AnalyticsPayload struct {
	Payload models.AnalyticsResponse `json:"payload"`
}

type ForecastPayload struct {
	Payload models.BalancePredictResponse `json:"payload"`
}

type RatePayload struct {
	Payload struct {
		Rate float64 `json:"rate" example:"19.5"`
	} `json:"payload"`
}
