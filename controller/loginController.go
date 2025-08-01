package controller

import (
	"contactapi/db"
	"contactapi/model"
	"contactapi/utils"
	"encoding/json"
	"net/http"
	"time"
)

type LoginRequest struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var input model.Register
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	var dbUser model.Register
	if err := db.DB.Where("user_id = ? AND user_name = ?", input.UserID, input.UserName).First(&dbUser).Error; err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	if !utils.CheckPasswordHash(input.Password, dbUser.Password) {
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	var user model.User
	if err := db.DB.Where("user_id = ?", input.UserID).First(&user).Error; err != nil {
		http.Error(w, "User info not found", http.StatusInternalServerError)
		return
	}

	tokenString, err := utils.GenerateJWT(user.UserID, user.IsAdmin, user.IsActive)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}


	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    tokenString,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   false, 
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	
	response := map[string]interface{}{
		"message":   "Login successful",
		"user_id":   user.UserID,
		"username":  dbUser.UserName,
		"is_admin":  user.IsAdmin,
		"is_active": user.IsActive,
		"token":     tokenString,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
