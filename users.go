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
	IsChirpyRed bool `json:"is_chirpy_red"`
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
		IsChirpyRed: user.IsChirpyRed,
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
		token, err := auth.MakeJWT(user.ID, cfg.jwt_secret)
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
			IsChirpyRed: user.IsChirpyRed,
		}

		respondWithJSON(w, http.StatusOK, return_user)
		return
	}
	respondWithError(w, http.StatusUnauthorized, "Can't log you in with that email/password combo")

}
func (cfg *apiConfig) refreshToken(w http.ResponseWriter, r *http.Request) {
	type refresh struct {
		Token string `json:"token"`
	}

	token_id, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find a valid refresh token")
		return
	}

	token, err := cfg.dbQueries.GetToken(r.Context(), token_id)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find a valid refresh token in DB")
		return
	}

	if token.RevokedAt.Valid || time.Now().After(token.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "Refresh token invalid")
		return
	}

	user, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), token_id)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find a valid user for this token")
		return
	}

	jwt_token, err := auth.MakeJWT(user.ID, cfg.jwt_secret) 
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't generate token")
		return
	}

	respondWithJSON(w, http.StatusOK, refresh{
		Token: jwt_token,
	})

}

func (cfg *apiConfig) revoke(w http.ResponseWriter, r *http.Request) {
	token_id, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find a valid refresh token")
		return
	}

	token, err := cfg.dbQueries.GetToken(r.Context(), token_id)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find a valid refresh token in DB")
		return
	}

	if token.RevokedAt.Valid || time.Now().After(token.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "Refresh token invalid")
		return
	}

	err = cfg.dbQueries.RevokeToken(r.Context(), token_id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't revoke token")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) updateUser(w http.ResponseWriter, r *http.Request) {
	type updateUser struct{
		Email string `json:"email"`
		Password string `json:"password"`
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
	params_user := updateUser{}
	err = decoder.Decode(&params_user)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	hashed_password, err := auth.HashPassword(params_user.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash password")
		return
	}

	params := database.UpdateUserParams{
		ID: userID,
		Email: params_user.Email,
		HashedPassword: hashed_password,
	}

	user, err := cfg.dbQueries.UpdateUser(r.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user")
		return
	}

	return_user := User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, return_user)

}

