package user

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/maddox-bayn/ecom/cmd/utils"
	"github.com/maddox-bayn/ecom/types"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.handlelogin).Methods("POST")
	router.HandleFunc("/register", h.handleresister).Methods("POST")
}

func (h *Handler) handlelogin(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) handleresister(w http.ResponseWriter, r *http.Request) {
	// get json payload
	var payload types.RegisterUserPayload
	if err := utils.ParseJson(r, payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
	}
	// checkif the user exists
	// if tit doesnt we create the newuser
}
