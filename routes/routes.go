package routes

import (
	"starter-kit-go/controllers"

	"github.com/gorilla/mux"
)

func RegisterRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/login", controllers.LoginHandler).Methods("POST")

	return r
}
