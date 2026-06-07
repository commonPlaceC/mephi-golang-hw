package handler

import (
	"encoding/json"
	"net/http"

	"github.com/alexey/rubank/internal/middleware"
	"github.com/alexey/rubank/internal/models"
	"github.com/gorilla/mux"
)

// IssueCard godoc
// @Summary      Выпустить виртуальную карту
// @Tags         cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreateCardRequest true "Привязка к счёту"
// @Success      201 {object} handler.CardPayload
// @Router       /cards [post]
func (a *API) IssueCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	var req models.CreateCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	card, err := a.cards.CreateVirtual(userID, &req)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]interface{}{"payload": card})
}

// ListCards godoc
// @Summary      Список карт пользователя
// @Tags         cards
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} handler.CardsPayload
// @Router       /cards [get]
func (a *API) ListCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	cards, err := a.cards.List(userID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": cards})
}

// GetCard godoc
// @Summary      Получить данные карты
// @Tags         cards
// @Produce      json
// @Security     BearerAuth
// @Param        cardId path string true "ID карты"
// @Success      200 {object} handler.CardPayload
// @Router       /cards/{cardId} [get]
func (a *API) GetCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	cardID := mux.Vars(r)["cardId"]
	card, err := a.cards.Get(userID, cardID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": card})
}

// PayWithCard godoc
// @Summary      Оплата картой
// @Tags         cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        cardId path string true "ID карты"
// @Param        request body models.PayCardRequest true "Сумма и CVV"
// @Success      200 {object} handler.TextPayload
// @Router       /cards/{cardId}/pay [post]
func (a *API) PayWithCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	var req models.PayCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	cardID := mux.Vars(r)["cardId"]
	if err := a.cards.Pay(userID, cardID, &req); err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"payload": "payment successful"})
}
