package handlers

import (
	"encoding/json"
	"net/http"

	"linkedin-automation-go/models"
	"linkedin-automation-go/services"
)

func ConnectionHandler(w http.ResponseWriter, r *http.Request) {

	var req models.ConnectionRequest
	json.NewDecoder(r.Body).Decode(&req)

	services.SendConnection(req)

	w.Write([]byte("Connection request sent"))
}
