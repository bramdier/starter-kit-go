package controllers

import (
	"encoding/json"
	"net/http"
	"starter-kit-go/services"
	"starter-kit-go/utils"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := services.Login(req.Email, req.Password)
	if err != nil || user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	token, _ := utils.GenerateJWT(user.ID, user.Email)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
