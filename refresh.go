package main

import (
	"net/http"
	"time"

	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
)

func (apiCfg *apiConfig) refreshHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type respBodyToken struct {
			Token string `json:"token"`
		}
		respToken := respBodyToken{}
		reqToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}
		refreshToken, err := dbQ.GetToken(r.Context(), reqToken)
		if err != nil || refreshToken.RevokedAt.Valid || (time.Now().Compare(refreshToken.ExpiresAt) > -1) {
			respondWithError(w, 401, "", err)
			return
		}
		NewToken, err := auth.MakeJWT(refreshToken.UserID, apiCfg.jwtKey, time.Duration(3600)*time.Second)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}
		respToken.Token = NewToken
		respondWithJSON(w, 200, respToken)

	}
}
