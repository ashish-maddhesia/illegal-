package controllers

import (
	"backend/models"
	"backend/utils"
	"encoding/json"
	"net/http"
)

func GetAlerts(w http.ResponseWriter, r *http.Request) {
	var alerts []models.Alert
	utils.DB.Find(&alerts)
	json.NewEncoder(w).Encode(alerts)
}

func CreateAlert(w http.ResponseWriter, r *http.Request) {
	var alert models.Alert
	json.NewDecoder(r.Body).Decode(&alert)
	utils.DB.Create(&alert)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(alert)
}
