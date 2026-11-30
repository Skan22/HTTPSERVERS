package main

import (
	"encoding/json"
	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
	"github.com/google/uuid"
	"net/http"
	"time"
)

type respBodyUser struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

// no error handling or bad request logic implemented yet
func createUserHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type request struct {
			Password string `json:"password"`
			Email    string `json:"email"`
		}

		req := request{}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			//
		}
		hashed_password, err := auth.HashPassword(req.Password)
		if err != nil {
			//
		}
		DbUser, _ := dbQ.CreateUser(r.Context(), database.CreateUserParams{Email: req.Email, HashedPassword: hashed_password})

		respBodyUser := respBodyUser{
			ID:          DbUser.ID,
			CreatedAt:   DbUser.CreatedAt,
			UpdatedAt:   DbUser.UpdatedAt,
			Email:       DbUser.Email,
			IsChirpyRed: DbUser.IsChirpyRed,
		}

		dat, err := json.Marshal(&respBodyUser)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write(dat)

	}
}

func (apiCfg *apiConfig) updateUserInfoHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type request struct {
			Password string `json:"password"`
			Email    string `json:"email"`
		}

		req := request{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			respondWithError(w, 400, "invalid json", err)
			return
		}

		reqToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}

		validatedID, err := auth.ValidateJWT(reqToken, apiCfg.jwtKey)
		hashed_password, err := auth.HashPassword(req.Password)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}
		User, err := dbQ.UpdateUserEmailandPassword(r.Context(), database.UpdateUserEmailandPasswordParams{ID: validatedID, Email: req.Email, HashedPassword: hashed_password})
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}

		respBodyUser := respBodyUser{
			ID:          User.ID,
			CreatedAt:   User.CreatedAt,
			UpdatedAt:   User.UpdatedAt,
			Email:       User.Email,
			IsChirpyRed: User.IsChirpyRed,
		}
		respondWithJSON(w, 200, respBodyUser)

	}
}
