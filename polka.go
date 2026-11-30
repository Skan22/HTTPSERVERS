package main

import (
	"encoding/json"
	"net/http"

	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) polkaWebhookHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type Data struct {
			UserID uuid.UUID `json:"user_id"`
		}
		type request struct {
			Event string `json:"event"`
			Data  Data   `json:"data"`
		}
		RequestApiKey, err := auth.GetAPIKey(r.Header)
		if err != nil || RequestApiKey != apiCfg.polkaKey {
			respondWithError(w, 401, "", err)
			return
		}
		req := request{}
		err = json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			respondWithError(w, 400, "invalid json", err)
			return
		}

		if req.Event != "user.upgraded" {
			w.WriteHeader(204)
			return
		} else {
			err = dbQ.UpgradeUserToChirpyRedByID(r.Context(), req.Data.UserID)
			if err != nil {
				respondWithError(w, 404, "Bla bla ", err)
				return
			}
			w.WriteHeader(204)

		}

	}
}
