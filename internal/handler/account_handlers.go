package handler

import (
	"encoding/json"
	"net/http"

	"github.com/alexey/rubank/internal/middleware"
	"github.com/alexey/rubank/internal/models"
	"github.com/gorilla/mux"
)

// CreateAccount godoc
// @Summary      Создать банковский счёт
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Success      201 {object} handler.AccountPayload
// @Failure      401 {object} handler.FailResponse
// @Failure      500 {object} handler.FailResponse
// @Router       /accounts [post]
func (a *API) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	account, err := a.accounts.Create(userID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]interface{}{"payload": account})
}

// ListAccounts godoc
// @Summary      Список счетов пользователя
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} handler.AccountsPayload
// @Failure      401 {object} handler.FailResponse
// @Failure      500 {object} handler.FailResponse
// @Router       /accounts [get]
func (a *API) ListAccounts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	accounts, err := a.accounts.GetUserAccounts(userID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": accounts})
}

// GetAccount godoc
// @Summary      Получить счёт по ID
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Param        accountId path string true "ID счёта"
// @Success      200 {object} handler.AccountPayload
// @Failure      401 {object} handler.FailResponse
// @Failure      403 {object} handler.FailResponse
// @Failure      404 {object} handler.FailResponse
// @Router       /accounts/{accountId} [get]
func (a *API) GetAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	accountID := mux.Vars(r)["accountId"]
	account, err := a.accounts.GetAccount(userID, accountID)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": account})
}

// TopUpAccount godoc
// @Summary      Пополнить счёт
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        accountId path string true "ID счёта"
// @Param        request body models.AmountRequest true "Сумма пополнения"
// @Success      200 {object} handler.TextPayload
// @Router       /accounts/{accountId}/deposit [post]
func (a *API) TopUpAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	var req models.AmountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	accountID := mux.Vars(r)["accountId"]
	if err := a.accounts.TopUp(userID, accountID, req.Amount); err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"payload": "deposit successful"})
}

// ChargeAccount godoc
// @Summary      Списать средства со счёта
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        accountId path string true "ID счёта"
// @Param        request body models.AmountRequest true "Сумма списания"
// @Success      200 {object} handler.TextPayload
// @Router       /accounts/{accountId}/withdraw [post]
func (a *API) ChargeAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	var req models.AmountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	accountID := mux.Vars(r)["accountId"]
	if err := a.accounts.Charge(userID, accountID, req.Amount); err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"payload": "withdrawal successful"})
}

// TransferFunds godoc
// @Summary      Перевод между счетами
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.TransferRequest true "Данные перевода"
// @Success      200 {object} handler.TextPayload
// @Router       /transfer [post]
func (a *API) TransferFunds(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}
	var req models.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	if err := a.accounts.Transfer(userID, &req); err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"payload": "transfer successful"})
}
