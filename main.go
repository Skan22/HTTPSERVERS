package main

import (
	"database/sql"

	"fmt"
	"log"
	"net/http"

	"os"
	"sync/atomic"

	"github.com/Skan22/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const port = "8080"
const rootdir = "."

type apiConfig struct {
	fileServerHits atomic.Int32
	platform       string
	jwtKey         string
	polkaKey       string
}

func main() {

	godotenv.Load()
	apiCfg := apiConfig{}
	// Database inits
	dbUrl := os.Getenv("DB_URL")
	apiCfg.platform = os.Getenv("PLATFORM")
	apiCfg.jwtKey = os.Getenv("JWT_SECRET")
	apiCfg.polkaKey = os.Getenv("POLKA_KEY")
	//JWTBytes,err:=base64.StdEncoding.DecodeString(apiCfg.jwtKey)

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Printf("Error initiating DB")
	}
	dbQueries := database.New(db)

	RequestRouter := http.NewServeMux()

	Server := &http.Server{
		Addr:    ":" + port,
		Handler: RequestRouter,
	}

	RequestRouter.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(rootdir)))))
	RequestRouter.Handle("GET /api/healthz", healthHandler())
	RequestRouter.Handle("GET /admin/metrics", apiCfg.metricsHandler())
	RequestRouter.Handle("POST /admin/reset", apiCfg.resetHandler(dbQueries))
	RequestRouter.Handle("GET /api/chirps", GetChirpsHandler(dbQueries))
	RequestRouter.Handle("POST /api/chirps", apiCfg.CreateChirpHandler(dbQueries))
	RequestRouter.Handle("POST /api/users", createUserHandler(dbQueries))
	RequestRouter.Handle("GET /api/chirps/{chirpID}", GetChirpHandler(dbQueries))
	RequestRouter.Handle("DELETE /api/chirps/{chirpID}", apiCfg.DeleteChirpHandler(dbQueries))
	RequestRouter.Handle("POST /api/login", apiCfg.loginHandler(dbQueries))
	RequestRouter.Handle("POST /api/refresh", apiCfg.refreshHandler(dbQueries))
	RequestRouter.Handle("POST /api/revoke", apiCfg.revokeHandler(dbQueries))
	RequestRouter.Handle("PUT /api/users", apiCfg.updateUserInfoHandler(dbQueries))
	RequestRouter.Handle("POST /api/polka/webhooks", apiCfg.polkaWebhookHandler(dbQueries))
	fmt.Printf("Serving files from :  %s \n on port  : %s", rootdir, port)
	log.Fatal(Server.ListenAndServe())

}
