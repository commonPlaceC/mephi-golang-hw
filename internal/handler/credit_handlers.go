package handler

import (
	"encoding/json"
	"net/http"

	"github.com/alexey/rubank/internal/middleware"
	"github.com/alexey/rubank/internal/models"
	"github.com/gorilla/mux"
)

// OpenCredit godoc
// @Summary      Оформить кредит
// @Tags         credits
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreateCreditRequest true "Параметры кредита"
// @Success      201 {object} handler.CreditPayload
// @Router       /credits [post]
func (a *API) OpenCredit(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	var req models.CreateCreditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	credit, err := a.credits.Create(userID, &req)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]interface{}{"payload": credit})
}

// ListCredits godoc
// @Summary      Список кредитов пользователя
// @Tags         credits
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} handler.CreditsPayload
// @Router       /credits [get]
func (a *API) ListCredits(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	credits, err := a.credits.List(userID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": credits})
}

// GetCreditSchedule godoc
// @Summary      График платежей по кредиту
// @Tags         credits
// @Produce      json
// @Security     BearerAuth
// @Param        creditId path string true "ID кредита"
// @Success      200 {object} handler.SchedulesPayload
// @Router       /credits/{creditId}/schedule [get]
func (a *API) GetCreditSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	creditID := mux.Vars(r)["creditId"]
	schedule, err := a.credits.GetSchedule(userID, creditID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": schedule})
}
