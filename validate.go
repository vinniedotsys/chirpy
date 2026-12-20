package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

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

func validate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type response struct {
		Cleaned_body string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	respondWithJSON(w, 200, response{
		Cleaned_body: sanitize(params.Body),
	})

}

