package controller

import (
	"contactapi/db"
	"contactapi/model"
	"contactapi/utils"
	"encoding/json"
	"fmt"
	"net/http"
)

type RegisterRequest struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var user model.User
	if err := db.DB.Where("user_id = ? AND first_name = ?", req.UserID, req.Username).First(&user).Error; err != nil {
		http.Error(w, "UserID and Username not found", http.StatusBadRequest)
		return
	}

	var existing model.Register
	if err := db.DB.Where("user_id = ?", req.UserID).First(&existing).Error; err == nil {
		http.Error(w, "User already registered", http.StatusBadRequest)
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	fmt.Println("Hashed password:", hashedPassword) 

	register := model.Register{
		UserID:   req.UserID,
		UserName: req.Username,
		Password: hashedPassword,
		Email:    req.Email,
	}

	if err := db.DB.Create(&register).Error; err != nil {
		http.Error(w, "Failed to register", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Registration successful",
	})
}
