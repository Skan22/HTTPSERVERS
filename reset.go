package main

import "net/http"

func (cfg *apiConfig) resetMetricsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.platform != "dev"{
				w.WriteHeader(http.StatusForbidden)
		}else{
			cfg.fileServerHits.Store(0)
			w.WriteHeader(http.StatusOK)
		}

	}

}
