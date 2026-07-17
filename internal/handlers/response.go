package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func WriteERPNextError(w http.ResponseWriter, err error) {
	log.Printf("ERPNext request: %v", err)

	WriteJSON(w, http.StatusBadGateway, map[string]string{
		"error": "failed to load data from ERPNext",
	})
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}