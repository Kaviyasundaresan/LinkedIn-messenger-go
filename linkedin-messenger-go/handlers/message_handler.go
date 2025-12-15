package handlers

import (
	"encoding/json"
	"net/http"

	"linkedin-automation-go/models"
	"linkedin-automation-go/services"
)

func MessageHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var msg models.Message
	err := json.NewDecoder(r.Body).Decode(&msg)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	services.SendMessage(msg)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Message sent successfully"))
}
