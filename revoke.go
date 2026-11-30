package main

import (
	"net/http"

	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
)

func (apiCfg *apiConfig) revokeHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}

		err = dbQ.RevokeToken(r.Context(), reqToken)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}
		w.WriteHeader(204)

	}
}
