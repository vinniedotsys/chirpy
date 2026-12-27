package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/vinniedotsys/chirpy/internal/auth"
	"github.com/vinniedotsys/chirpy/internal/database"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token	  string    `json:"token"`
	Refresh_token string `json:"refresh_token"`
}

func (cfg *apiConfig) addUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	hashed_password, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash password")
		return
	}

	userParams := database.CreateUserParams{
		Email: params.Email,
		HashedPassword: hashed_password,
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), userParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create user")
		return
	}

	return_user := User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
	}

	respondWithJSON(w, http.StatusCreated, return_user)
}


func (cfg *apiConfig) loginUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	user, err := cfg.dbQueries.GetUser(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get user")
		return
	}

	check, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't verify password")
		return
	}

	if check {
		expiring := time.Duration(3600) * time.Second
		
		token, err := auth.MakeJWT(user.ID, cfg.jwt_secret, expiring)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't generate token")
			return
		}
		
		refresh_token := auth.MakeRefreshToken()

		refresh_params := database.CreateRefreshTokenParams{
			Token: refresh_token,
			UserID: user.ID,
			ExpiresAt: time.Now().AddDate(0, 0, 60),
		}

		db_rtoken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), refresh_params)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't generate refresh token")
			return
		}

		return_user := User{
			ID: user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email: user.Email,
			Token: token,
			Refresh_token: db_rtoken.Token,
		}

		respondWithJSON(w, http.StatusOK, return_user)
		return
	}
	respondWithError(w, http.StatusUnauthorized, "Can't log you in with that email/password combo")

}
