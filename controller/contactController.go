package controller

import (
	middleware "contactapi/middleWare"
	"contactapi/model"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/jinzhu/gorm"
)

var database *gorm.DB

func SetDatabase(db *gorm.DB) {
	database = db
}



func GetContacts(w http.ResponseWriter, r *http.Request) {
	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || !currentUser.IsStaff() {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var contacts []model.Contact
	if err := database.Where("user_id = ? AND is_active = true", currentUser.UserID).Find(&contacts).Error; err != nil {
		http.Error(w, "Failed to retrieve contacts", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(contacts)
}

func GetContactByID(w http.ResponseWriter, r *http.Request) {
	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || !currentUser.IsStaff() {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	contactIdStr := mux.Vars(r)["contactId"]
	contactId, err := strconv.Atoi(contactIdStr)
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	var contact model.Contact
	if err := database.First(&contact, contactId).Error; err != nil || contact.UserID != currentUser.UserID {
		http.Error(w, "Contact not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(contact)
}

func CreateContact(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || currentUser == nil {
		http.Error(w, "Unauthorized: user not found", http.StatusUnauthorized)
		return
	}

	if !currentUser.IsStaff() {
		http.Error(w, "Forbidden: only staff can create contacts", http.StatusForbidden)
		return
	}

	contact := &model.Contact{
		UserID:   currentUser.UserID,
		FName:    reqBody.FirstName,
		LName:    reqBody.LastName,
		IsActive: true,
	}

	if err := database.Create(contact).Error; err != nil {
		http.Error(w, "Failed to store contact in database", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "contact created",
		"contact_id": contact.ID,
		"user_id":    contact.UserID,
		"first_name": contact.FName,
		"last_name":  contact.LName,
		"is_active":  contact.IsActive,
	})
}

func UpdateContactByID(w http.ResponseWriter, r *http.Request) {
	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || !currentUser.IsStaff() {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	contactIdStr := mux.Vars(r)["contactId"]
	contactId, err := strconv.Atoi(contactIdStr)
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	var contact model.Contact
	if err := database.First(&contact, contactId).Error; err != nil || contact.UserID != currentUser.UserID {
		http.Error(w, "Contact not found", http.StatusNotFound)
		return
	}

	var reqBody map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if err := database.Model(&contact).Updates(reqBody).Error; err != nil {
		http.Error(w, "Failed to update contact", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("Contact updated successfully"))
}

func DeleteContactByID(w http.ResponseWriter, r *http.Request) {

	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || !currentUser.IsStaff() {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	contactIdStr := mux.Vars(r)["contactId"]
	contactId, err := strconv.Atoi(contactIdStr)
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	var Delcontact model.Contact
	if err := database.First(&Delcontact, contactId).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
	}

	Delcontact.IsActive = false
	if err := database.Save(&Delcontact).Error; err != nil {
		http.Error(w, "failed to deactivate user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "user deactivated successfully",
		"user_id":   Delcontact.ContactID,
		"is_active": Delcontact.IsActive,
	})
}
