package controller

import (
	middleware "contactapi/middleWare"
	"contactapi/model"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func CreateContactDetail(w http.ResponseWriter, r *http.Request) {
	currentUser, err := middleware.GetUserFromContext(r)
	if err != nil || !currentUser.IsStaff() {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	contactID, err := strconv.Atoi(vars["contactId"])
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	var req model.ContactDetail
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input format", http.StatusBadRequest)
		return
	}

	var contact model.Contact
	if err := database.First(&contact, contactID).Error; err != nil || contact.UserID != currentUser.UserID {
		http.Error(w, "Contact not found or not authorized", http.StatusNotFound)
		return
	}

	req.ContactID = contactID

	if err := database.Create(&req).Error; err != nil {
		http.Error(w, "Failed to create contact detail", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

func GetAllContactDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contactID, err := strconv.Atoi(vars["contactId"])
	if err != nil {
		http.Error(w, "Invalid contact ID", http.StatusBadRequest)
		return
	}

	var contact model.Contact
	if err := database.Preload("ContactDetails").First(&contact, contactID).Error; err != nil {
		http.Error(w, "Contact not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(contact.ContactDetails)
}

func GetContactDetailById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	detailID, err := strconv.Atoi(vars["contactDetailId"])
	if err != nil {
		http.Error(w, "Invalid detail ID", http.StatusBadRequest)
		return
	}

	var detail model.ContactDetail
	if err := database.First(&detail, detailID).Error; err != nil {
		http.Error(w, "Contact detail not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(detail)
}

func UpdateContactDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	detailID, err := strconv.Atoi(vars["contactDetailId"])
	if err != nil {
		http.Error(w, "Invalid detail ID", http.StatusBadRequest)
		return
	}

	var updateData map[string]string
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	param := updateData["param"]
	value := updateData["value"]

	if param != "Type" && param != "Value" {
		http.Error(w, "Invalid update parameter", http.StatusBadRequest)
		return
	}

	var detail model.ContactDetail
	if err := database.First(&detail, detailID).Error; err != nil {
		http.Error(w, "Contact detail not found", http.StatusNotFound)
		return
	}

	if err := database.Model(&detail).Update(param, value).Error; err != nil {
		http.Error(w, "Failed to update", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(detail)
}

func DeleteContactDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	detailID, err := strconv.Atoi(vars["contactDetailId"])
	if err != nil {
		http.Error(w, "Invalid detail ID", http.StatusBadRequest)
		return
	}

	if err := database.Delete(&model.ContactDetail{}, detailID).Error; err != nil {
		http.Error(w, "Failed to delete contact detail", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
