package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)


func (cfg *apiConfig) polkaWebhook(w http.ResponseWriter, r *http.Request) {
	type webhook struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	webhook_params := webhook{}
	err := decoder.Decode(&webhook_params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	if webhook_params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	user, err := cfg.dbQueries.GetUserFromID(r.Context(), webhook_params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found")
	}

	err = cfg.dbQueries.UpgradeUserToRed(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "User upgrade user")
	}

	w.WriteHeader(http.StatusNoContent)
}
