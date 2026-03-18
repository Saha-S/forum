package handlers

import (
	"encoding/json"
	"literary-lions-forum/internal/database"
	"literary-lions-forum/internal/middleware"
	"net/http"
	"strconv"
)

func HandleReaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUser(r)
	if user == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "login_required"})
		return
	}

	targetType := r.FormValue("target_type")
	targetID, err := strconv.Atoi(r.FormValue("target_id"))
	if err != nil {
		http.Error(w, "Invalid target", http.StatusBadRequest)
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil || (value != 1 && value != -1) {
		http.Error(w, "Invalid reaction value", http.StatusBadRequest)
		return
	}

	if targetType != "post" && targetType != "comment" {
		http.Error(w, "Invalid target type", http.StatusBadRequest)
		return
	}

	err = database.ToggleReaction(user.ID, targetType, targetID, value)
	if err != nil {
		http.Error(w, "Failed to process reaction", http.StatusInternalServerError)
		return
	}

	likes, dislikes, _ := database.GetReactionCounts(targetType, targetID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{
		"likes":    likes,
		"dislikes": dislikes,
	})
}
