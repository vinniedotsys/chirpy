package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/vinniedotsys/chirpy/internal/auth"
)


func (cfg *apiConfig) polkaWebhook(w http.ResponseWriter, r *http.Request) {
	type webhook struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	api_key, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, fmt.Sprintf("Error parsing API key: %v", err))
		return
	}
	if api_key != cfg.polka_key {
		respondWithError(w, http.StatusForbidden, "Auth failure")
		return
	}

	decoder := json.NewDecoder(r.Body)
	webhook_params := webhook{}
	err = decoder.Decode(&webhook_params)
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
