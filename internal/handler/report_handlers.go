package handler

import (
	"net/http"
	"strconv"

	"github.com/alexey/rubank/internal/middleware"
	"github.com/gorilla/mux"
)

// GetAnalytics godoc
// @Summary      Финансовая аналитика
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        month query int false "Месяц (1-12)"
// @Param        year query int false "Год"
// @Success      200 {object} handler.AnalyticsPayload
// @Router       /analytics [get]
func (a *API) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	month, _ := strconv.Atoi(r.URL.Query().Get("month"))
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	data, err := a.analytics.GetAnalytics(userID, month, year)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": data})
}

// PredictBalance godoc
// @Summary      Прогноз баланса
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        accountId path string true "ID счёта"
// @Param        days query int false "Количество дней (1-365)" default(30)
// @Success      200 {object} handler.ForecastPayload
// @Router       /accounts/{accountId}/predict [get]
func (a *API) PredictBalance(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days == 0 {
		days = 30
	}
	accountID := mux.Vars(r)["accountId"]
	forecast, err := a.analytics.PredictBalance(userID, accountID, days)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": forecast})
}

// GetCentralRate godoc
// @Summary      Ключевая ставка ЦБ РФ
// @Tags         integrations
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} handler.RatePayload
// @Router       /rates/central [get]
func (a *API) GetCentralRate(w http.ResponseWriter, r *http.Request) {
	rate, err := a.credits.FetchRateWithMargin()
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": map[string]float64{"rate": rate}})
}
