package controller

import (
	"contactapi/db"
	middleware "contactapi/middleWare"

	"contactapi/model"

	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	userCtx, err := middleware.GetUserFromContext(r)
	if err != nil {
		http.Error(w, "unauthorized: user context missing", http.StatusUnauthorized)
		return
	}

	var Users []model.User
	if err := database.Find(&Users).Error; err != nil {
		http.Error(w, "Failed to fetch User ", http.StatusInternalServerError)
		return
	}

	allUsers := userCtx.GetAllUsers()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(allUsers)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		IsAdmin   bool   `json:"isAdmin"`
		IsActive  bool   `json:"isActive"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if reqBody.IsAdmin {
		newAdmin := model.NewAdmin(reqBody.FirstName, reqBody.LastName)
		newAdmin.IsActive = reqBody.IsActive

		if err := database.Create(newAdmin).Error; err != nil {
			http.Error(w, "Failed to store admin in database", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "admin created",
			"user_id":  newAdmin.UserID,
			"is_admin": newAdmin.IsAdmin,
		})
		return
	}

	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || currentUser == nil {
		http.Error(w, "Unauthorized: user not found", http.StatusUnauthorized)
		return
	}

	newStaff := currentUser.NewStaff(reqBody.FirstName, reqBody.LastName)
	if newStaff == nil {
		http.Error(w, "Unauthorized: only active admins can create staff", http.StatusUnauthorized)
		return
	}

	newStaff.IsActive = reqBody.IsActive

	if err := database.Create(newStaff).Error; err != nil {
		http.Error(w, "Failed to store staff in database", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "staff created",
		"user_id":  newStaff.UserID,
		"is_admin": newStaff.IsAdmin,
	})
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	admin, err := middleware.GetUserFromContext(r)
	if err != nil {
		http.Error(w, "unauthorized: admin context missing", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user id format", http.StatusBadRequest)
		return
	}

	var user model.User
	target := admin.GetUserById(id)
	if err := database.First(&user, id).Error; err != nil {
		http.Error(w, "User not found ", http.StatusNotFound)
	}

	if target == nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func UpdateUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	
	admin, err := middleware.GetUserFromContext(r)
	if err != nil || !admin.IsAdmin {
		http.Error(w, "unauthorized: only admins can update users", http.StatusUnauthorized)
		return
	}

	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	var input struct {
		FirstName *string `json:"firstName"`
		LastName  *string `json:"lastName"`
		IsActive  *bool   `json:"isActive"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON format", http.StatusBadRequest)
		return
	}

	var user model.User
	if err := db.DB.First(&user, id).Error; err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	updated := false
	if input.FirstName != nil && user.FirstName != *input.FirstName {
		user.FirstName = *input.FirstName
		updated = true
	}
	if input.LastName != nil && user.LastName != *input.LastName {
		user.LastName = *input.LastName
		updated = true
	}
	if input.IsActive != nil && user.IsActive != *input.IsActive {
		user.IsActive = *input.IsActive
		updated = true
	}

	if !updated {
		json.NewEncoder(w).Encode(map[string]string{
			"message": "no changes detected",
		})
		return
	}

	if err := db.DB.Save(&user).Error; err != nil {
		http.Error(w, "failed to update user", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"message": "user updated successfully",
		"user": map[string]any{
			"id":        user.UserID,
			"firstName": user.FirstName,
			"lastName":  user.LastName,
			"isActive":  user.IsActive,
		},
	})
}

func UpdateUserRoleByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")


	admin, err := middleware.GetUserFromContext(r)
	if err != nil || !admin.IsAdmin {
		http.Error(w, "unauthorized: only admins can update roles", http.StatusUnauthorized)
		return
	}

	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	var user model.User
	if err := db.DB.First(&user, id).Error; err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	var input struct {
		IsAdmin *bool `json:"isAdmin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.IsAdmin == nil {
		http.Error(w, "invalid JSON or missing isAdmin", http.StatusBadRequest)
		return
	}

	if user.IsAdmin == *input.IsAdmin {
		json.NewEncoder(w).Encode(map[string]string{
			"message": "user already has the specified role",
		})
		return
	}

	user.IsAdmin = *input.IsAdmin
	if err := db.DB.Save(&user).Error; err != nil {
		http.Error(w, "failed to update role", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"message": "user role updated successfully",
		"userId":  user.UserID,
		"isAdmin": user.IsAdmin,
	})
}

func DeleteUserByID(w http.ResponseWriter, r *http.Request) {
	admin, err := middleware.GetUserFromContext(r)
	if err != nil || !admin.IsAdmin {
		http.Error(w, "unauthorized: admin context missing or invalid", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user id format", http.StatusBadRequest)
		return
	}

	var user model.User
	if err := database.First(&user, id).Error; err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	user.IsActive = false
	if err := database.Save(&user).Error; err != nil {
		http.Error(w, "failed to deactivate user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "user deactivated successfully",
		"user_id":   user.UserID,
		"is_active": user.IsActive,
	})
}
