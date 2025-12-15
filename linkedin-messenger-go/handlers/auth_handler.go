package handlers

import (
	"net/http"

	"linkedin-automation-go/services"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {

	username := r.URL.Query().Get("username")

	ok := services.Login(username)
	if !ok {
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}

	w.Write([]byte("Login successful"))
}
