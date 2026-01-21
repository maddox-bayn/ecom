package api

import (
	"database/sql"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/maddox-bayn/ecom/service/user"
)

type APIserver struct {
	addr string
	db   *sql.DB
}

func NewApiServer(addr string, db *sql.DB) *APIserver {
	return &APIserver{
		addr: addr,
		db:   db,
	}
}

func (s *APIserver) Run() error {
	router := mux.NewRouter()
	subrouter := router.PathPrefix("/api/v1").Subrouter()

	userHandler := user.NewHandler()
	userHandler.RegisterRoutes(subrouter)

	return http.ListenAndServe(s.addr, router)
}
