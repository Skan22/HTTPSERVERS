package main

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"net/http"

	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
)

type respBodyUser struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token string `json:"token"`
	RefreshToken string `json:"refresh_token"`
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
			ID:        uuid.UUID(DbUser.ID),
			CreatedAt: DbUser.CreatedAt,
			UpdatedAt: DbUser.UpdatedAt,
			Email:     DbUser.Email,
		}

		dat, err := json.Marshal(&respBodyUser)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write(dat)

	}
}
