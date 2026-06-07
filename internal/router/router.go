package router

import (
	"net/http"

	"github.com/alexey/rubank/internal/handler"
	"github.com/alexey/rubank/internal/middleware"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func New(api *handler.API, jwtSecret string) http.Handler {
	r := mux.NewRouter()

	r.PathPrefix("/docs/").Handler(httpSwagger.WrapHandler)

	r.HandleFunc("/register", api.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", api.Login).Methods(http.MethodPost)

	auth := r.PathPrefix("/").Subrouter()
	auth.Use(middleware.AuthMiddleware(jwtSecret))

	auth.HandleFunc("/accounts", api.CreateAccount).Methods(http.MethodPost)
	auth.HandleFunc("/accounts", api.ListAccounts).Methods(http.MethodGet)
	auth.HandleFunc("/accounts/{accountId}", api.GetAccount).Methods(http.MethodGet)
	auth.HandleFunc("/accounts/{accountId}/deposit", api.TopUpAccount).Methods(http.MethodPost)
	auth.HandleFunc("/accounts/{accountId}/withdraw", api.ChargeAccount).Methods(http.MethodPost)
	auth.HandleFunc("/accounts/{accountId}/predict", api.PredictBalance).Methods(http.MethodGet)

	auth.HandleFunc("/transfer", api.TransferFunds).Methods(http.MethodPost)

	auth.HandleFunc("/cards", api.IssueCard).Methods(http.MethodPost)
	auth.HandleFunc("/cards", api.ListCards).Methods(http.MethodGet)
	auth.HandleFunc("/cards/{cardId}", api.GetCard).Methods(http.MethodGet)
	auth.HandleFunc("/cards/{cardId}/pay", api.PayWithCard).Methods(http.MethodPost)

	auth.HandleFunc("/credits", api.OpenCredit).Methods(http.MethodPost)
	auth.HandleFunc("/credits", api.ListCredits).Methods(http.MethodGet)
	auth.HandleFunc("/credits/{creditId}/schedule", api.GetCreditSchedule).Methods(http.MethodGet)

	auth.HandleFunc("/analytics", api.GetAnalytics).Methods(http.MethodGet)
	auth.HandleFunc("/rates/central", api.GetCentralRate).Methods(http.MethodGet)

	return r
}
