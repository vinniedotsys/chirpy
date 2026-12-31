package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vinniedotsys/chirpy/internal/auth"
	"github.com/vinniedotsys/chirpy/internal/database"
)


type responseChirp struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Cleaned_body string `json:"body"`
	User_id uuid.UUID `json:"user_id"`
}

func sanitize(message string) string{
	var sanitized []string
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Split(message, " ")
	for _, word := range words {
		if slices.Contains(badWords, strings.ToLower(word)) {
			sanitized = append(sanitized, "****")
		} else {
			sanitized = append(sanitized, word)
		}
	}
	return strings.Join(sanitized, " ")
}

func (cfg *apiConfig) validate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't extract auth token")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwt_secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}


	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	query_params := database.CreateChirpParams{
		Body: sanitize(params.Body),
		UserID: userID,
	}

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), query_params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Couldn't write to DB:\n %v", err))
		return
	}

	return_values := responseChirp{
		ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Cleaned_body: chirp.Body,
		User_id: chirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, return_values)

}

func (cfg *apiConfig) getChirps(w http.ResponseWriter, r *http.Request) {
	var chirps []database.Chirp
	var err error
	s := r.URL.Query().Get("author_id")
	if s == "" {
		chirps, err = cfg.dbQueries.GetAllChirps(r.Context())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps")
			return
		}
	} else {
		authorId, err := uuid.Parse(s)
		if err != nil {
			respondWithError(w, http.StatusNotFound, "Author not found")
			return
		}

		chirps, err = cfg.dbQueries.GetAllChirpsForAuthor(r.Context(), authorId)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps")
			return
		}
	}
	s = r.URL.Query().Get("sort")
	if s == "desc" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	}
	var return_values []responseChirp
	for _, chirp := range chirps {
		return_values = append(return_values, responseChirp{
			ID: chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Cleaned_body: chirp.Body,
			User_id: chirp.UserID,
		})
	}
	
	respondWithJSON(w, http.StatusOK, return_values)
}

func (cfg *apiConfig) getChirp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Couldn't convert ID: %v %v", err, r.PathValue("chirpID")))
		return
	}

	chirp, err := cfg.dbQueries.GetChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}

	respondWithJSON(w, http.StatusOK, responseChirp{
		ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Cleaned_body: chirp.Body,
		User_id: chirp.UserID,
	})

}

func (cfg *apiConfig) deleteChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't extract auth token")
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.jwt_secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	id, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Couldn't convert ID: %v %v", err, r.PathValue("chirpID")))
		return
	}

	chirp, err := cfg.dbQueries.GetChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}

	if chirp.UserID != userID {
		respondWithError(w, http.StatusForbidden, "You can't do this")
		return
	}

	err = cfg.dbQueries.DeleteChirp(r.Context(), chirp.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't delete Chirp")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
