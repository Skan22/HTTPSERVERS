package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Skan22/internal/auth"
	"github.com/Skan22/internal/database"
	"github.com/google/uuid"
)

type respBodyChirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (apiCfg *apiConfig) CreateChirpHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type parameters struct {
			Body string `json:"body"`
		}
		type returnVals struct {
			Valid       bool   `json:"valid"`
			Error       string `json:"error"`
			CleanedBody string `json:"body"`
		}

		params := parameters{}
		respBody := returnVals{}

		BearerToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			respondWithError(w, 500, " Error retriving bearer token", err)
			return
		}

		validatedID, err := auth.ValidateJWT(BearerToken, apiCfg.jwtKey)
		if err != nil {
			respondWithError(w, 401, "unathorized response", err)
			return
		}
		err = json.NewDecoder(r.Body).Decode(&params)

		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid JSON", err)
			return
		} else if utf8.RuneCountInString(params.Body) > 140 {

			respondWithError(w, http.StatusBadRequest, "Chirp is too long", err)

		} else {
			respBody.Valid = true
			respBody.CleanedBody = cleanBody(params.Body)
			arg := database.CreateChirpParams{
				Body:   respBody.CleanedBody,
				UserID: validatedID,
			}
			chirp, err := dbQ.CreateChirp(r.Context(), arg)
			if err != nil {

				respondWithError(w, 500, "internal server error", err)
				return
			}
			respBodyChirp := respBodyChirp{
				ID:        uuid.UUID(chirp.ID),
				CreatedAt: chirp.CreatedAt,
				UpdatedAt: chirp.UpdatedAt,
				Body:      chirp.Body,
				UserID:    validatedID,
			}
			respondWithJSON(w, http.StatusCreated, respBodyChirp)

		}

	}
}

func GetChirpHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := uuid.Parse(r.PathValue("chirpID"))
		chirp, err := dbQ.GetChirpbyID(r.Context(), id)
		if err != nil {
			respondWithError(w, 404, "Chirp Doesnt Exist", err)
			return
		}
		respBodyChirp := respBodyChirp{
			ID:        uuid.UUID(chirp.ID),
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    uuid.UUID(chirp.UserID),
		}
		respondWithJSON(w, http.StatusOK, respBodyChirp)

	}
}

func GetChirpsHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		AuthorReqParam := r.URL.Query().Get("author_id")
		SortingOrder := r.URL.Query().Get("sort")
		var AuthorID uuid.UUID
		var err error
		if AuthorReqParam != "" {
			AuthorID, err = uuid.Parse(AuthorReqParam)
			if err != nil {
				respondWithError(w, 400, "Invalid Request", err)
				return
			}
		} else {
			AuthorID = uuid.Nil
		}
		AuthorID, err = uuid.Parse(AuthorReqParam)

		var respBodyChirps []respBodyChirp
		Chirps, err := dbQ.GetAllChirps(r.Context())
		if err != nil {
			respondWithError(w, 500, "Error fetching chirps", err)
			return
		}
		//If the author_id query parameter is provided, the endpoint should return only the chirps for that author.
		//If the author_id query parameter is not provided, the endpoint should return all chirps
		for _, chirp := range Chirps {

			if AuthorID == chirp.UserID {
				respBodyChirps = append(respBodyChirps, respBodyChirp(chirp))
			} else if AuthorID == uuid.Nil {
				respBodyChirps = append(respBodyChirps, respBodyChirp(chirp))
			}

		}
		switch SortingOrder {
		case "asc":
			sort.Slice(respBodyChirps, func(i, j int) bool {
				return respBodyChirps[i].CreatedAt.Before(respBodyChirps[j].CreatedAt)
			})
		case "desc":
			sort.Slice(respBodyChirps, func(i, j int) bool {
				return respBodyChirps[i].CreatedAt.After(respBodyChirps[j].CreatedAt)
			})
		default:
			sort.Slice(respBodyChirps, func(i, j int) bool {
				return respBodyChirps[i].CreatedAt.Before(respBodyChirps[j].CreatedAt)
			})
		}

		respondWithJSON(w, http.StatusOK, respBodyChirps)
	}
}

func (apiCfg *apiConfig) DeleteChirpHandler(dbQ *database.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := uuid.Parse(r.PathValue("chirpID"))
		chirp, err := dbQ.GetChirpbyID(r.Context(), id)
		if err != nil {
			respondWithError(w, 404, "Chirp Doesnt Exist", err)
			return
		}
		reqToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}

		validatedID, err := auth.ValidateJWT(reqToken, apiCfg.jwtKey)
		if err != nil {
			respondWithError(w, 401, "blabla", err)
			return
		}
		if validatedID != chirp.UserID {
			respondWithError(w, 403, "blabla", err)
			return
		}
		err = dbQ.DeleteChirpbyID(r.Context(), chirp.ID)
		if err != nil {
			respondWithError(w, 500, "blabla", err)
			return
		}
		w.WriteHeader(204)

	}
}
func cleanBody(Body string) string {
	profaneWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	words := strings.Split(Body, " ")

	for i, word := range words {
		if _, exists := profaneWords[strings.ToLower(word)]; exists {
			words[i] = "****"
		}
	}

	return strings.Join(words, " ")
}
