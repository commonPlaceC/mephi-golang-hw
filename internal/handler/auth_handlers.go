package handler

import (
	"encoding/json"
	"net/http"

	"github.com/alexey/rubank/internal/models"
)

// Register godoc
// @Summary      Регистрация пользователя
// @Description  Создаёт нового пользователя. Email и username должны быть уникальными.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body models.RegisterRequest true "Данные регистрации"
// @Success      201 {object} handler.UserPayload
// @Failure      400 {object} handler.FailResponse
// @Failure      409 {object} handler.FailResponse
// @Failure      500 {object} handler.FailResponse
// @Router       /register [post]
func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	user, err := a.auth.Register(&req)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]interface{}{"payload": user})
}

// Login godoc
// @Summary      Аутентификация
// @Description  Возвращает JWT-токен со сроком действия 24 часа.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body models.LoginRequest true "Учётные данные"
// @Success      200 {object} handler.LoginPayload
// @Failure      400 {object} handler.FailResponse
// @Failure      403 {object} handler.FailResponse
// @Failure      500 {object} handler.FailResponse
// @Router       /login [post]
func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	token, err := a.auth.Login(&req)
	if err != nil {
		respondFail(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"payload": models.LoginResponse{Token: token}})
}
