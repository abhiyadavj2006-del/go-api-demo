package main

import (
	"encoding/json"
	"net/http"
)

// itemsHandler returns a small in-memory list as JSON.
func itemsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"items": []map[string]any{
			{"id": 1, "name": "example"},
			{"id": 2, "name": "demo"},
		},
	})
}
