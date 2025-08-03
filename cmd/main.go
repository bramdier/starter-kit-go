package main

import (
	"log"
	"net/http"
	"os"

	"starter-kit-go/config"
	"starter-kit-go/routes"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDB()
	router := routes.RegisterRoutes()

	log.Println("Server running on port", os.Getenv("PORT"))
	log.Fatal(http.ListenAndServe(":"+os.Getenv("PORT"), router))
}
