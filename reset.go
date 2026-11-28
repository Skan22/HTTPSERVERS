package main

import (
	"log"
	"net/http"

	"github.com/Skan22/internal/database"
)

func (cfg *apiConfig) resetHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.platform != "dev" {
			w.WriteHeader(http.StatusForbidden)
		} else {
			cfg.fileServerHits.Store(0)
			err := dbQ.DeleteAllUsers(r.Context())
			if err != nil {
				log.Println(err)
			}
			w.WriteHeader(http.StatusOK)
		}

	}

}
