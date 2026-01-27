package user

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/maddox-bayn/ecom/cmd/utils"
	"github.com/maddox-bayn/ecom/service/auth"
	"github.com/maddox-bayn/ecom/types"
)

type Handler struct {
	store types.UserStore
}

func NewHandler(Store types.UserStore) *Handler {
	return &Handler{store: Store}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.handleLogin).Methods("POST")
	router.HandleFunc("/register", h.handleRegister).Methods("POST")
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	// get json payload
	var payload types.RegisterUserPayload
	if err := utils.ParseJson(r, payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
	}
	// checkif the user exists

	_, err := h.store.GetUserByEmail(payload.Email)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("user with email %s already exists", payload.Email))
		return
	}

	hashedPassward, err := auth.HashedPasswaord(payload.Password)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	// if it doesnt we create the newuser

	err = h.store.CreateUser(types.User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		Password:  hashedPassward,
	})
	utils.WriteJson(w, http.StatusCreated, nil)
}
