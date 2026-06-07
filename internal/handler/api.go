package handler

import "github.com/alexey/rubank/internal/service"

type API struct {
	auth      *service.AuthService
	accounts  *service.AccountService
	cards     *service.CardService
	credits   *service.CreditService
	analytics *service.AnalyticsService
}

func NewAPI(
	auth *service.AuthService,
	accounts *service.AccountService,
	cards *service.CardService,
	credits *service.CreditService,
	analytics *service.AnalyticsService,
) *API {
	return &API{
		auth:      auth,
		accounts:  accounts,
		cards:     cards,
		credits:   credits,
		analytics: analytics,
	}
}
