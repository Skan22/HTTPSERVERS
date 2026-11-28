package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig)loginHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type request struct {
			Password string `json:"password"`
			Email    string `json:"email"`
			ExpiresIn int `json:"expires_in_seconds"`
		}
		req := request{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			//
		}
		User, err := dbQ.GetUserByEmail(r.Context(), req.Email)
		if err != nil {
			respondWithError(w, 401, "", err)
			return
		}
		ok, err := auth.CheckPasswordHash(req.Password, User.HashedPassword)
		if err != nil {
			respondWithError(w, 401, "", err)
			return
		}
		
		if ok {
			if req.ExpiresIn>3600 || req.ExpiresIn==0{
				req.ExpiresIn= 3600
			}
			Token,err:=auth.MakeJWT(uuid.UUID(User.ID),apiCfg.jwtKey,time.Duration(req.ExpiresIn)*time.Second)
			if err!=nil{
				respondWithError(w, 500, "", err)
				return
			}
			respondWithJSON(w, 200, respBodyUser{
				ID:        uuid.UUID(User.ID),
				CreatedAt: User.CreatedAt,
				UpdatedAt: User.UpdatedAt,
				Email:     User.Email,
				Token: Token,
			})
		} else {
			respondWithError(w, 401, "", err)
			return

		}
	}
}
