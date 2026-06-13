package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/IOU4/chirpy/internal/auth"
	"github.com/IOU4/chirpy/internal/database"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	hits        atomic.Int32
	dbUrl       string
	platform    string
	tokenSecret string
}

func main() {
	godotenv.Load()
	cfg := apiConfig{
		dbUrl:    os.Getenv("DB_URL"),
		platform: os.Getenv("PLATFROM"),
		tokenSecret: os.Getenv("TOKEN_SECRET"),
	}
	db, err := sql.Open("postgres", cfg.dbUrl)
	if err != nil {
		log.Fatal("couldn't connect to db")
	}
	dbqueries := database.New(db)
	_ = dbqueries
	serveMux := http.NewServeMux()
	server := http.Server{
		Handler: serveMux,
		Addr:    ":8080",
	}

	indexHandler := cfg.middlewareHitsIncrementer(http.StripPrefix("/app", http.FileServer(new(http.Dir))))
	serveMux.Handle("/app/", indexHandler)

	serveMux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		r.Header.Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	serveMux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		r.Header.Add("Content-Type", "text/html")
		w.WriteHeader(200)
		hits := cfg.hits.Load()
		body := getMetricsPage(hits)
		w.Write([]byte(body))
	})

	serveMux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		if cfg.platform != "dev" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		err := dbqueries.DeleteAllUsers(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		r.Header.Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
	})

	serveMux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		type user struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		decoder := json.NewDecoder(r.Body)
		requestParams := user{}
		err := decoder.Decode(&requestParams)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		createUserParams := database.CreateUserParams{}
		createUserParams.Email = requestParams.Email
		createUserParams.HashedPassword, err = auth.HashPassword(requestParams.Password)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		createdUser, err := dbqueries.CreateUser(r.Context(), createUserParams)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		response, err := json.Marshal(MapDbUserToUser(createdUser))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Write(response)
	})

	serveMux.HandleFunc("POST /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		bearerToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error()))
			return
		}
		userID, err := auth.ValidateJWT(bearerToken, cfg.tokenSecret)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error()))
			return
		}
		w.Header().Add("Content-Type", "application/json")
		decoder := json.NewDecoder(r.Body)
		params := map[string]string{}
		err = decoder.Decode(&params)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		if len(params["body"]) > 140 {
			response, err := json.Marshal(map[string]string{"error": "Chirp is too long"})
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(err.Error()))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			w.Write(response)
			return
		}
		params["body"] = cleanBody(params["body"])
		createParams := database.CreateChirpParams{}
		createParams.Body = params["body"]
		createParams.UserID = userID
		createdChirp, err := dbqueries.CreateChirp(r.Context(), createParams)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		response, err := json.Marshal(MapDbChirpToChirp(createdChirp))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Write(response)
	})

	serveMux.HandleFunc("GET /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		dbChirps, err := dbqueries.GetAllChirps(r.Context())
		chirps := make([]Chirp, len(dbChirps))
		for i := range dbChirps {
			chirps[i] = MapDbChirpToChirp(dbChirps[i])
		}
		response, err := json.Marshal(chirps)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(response)
	})

	serveMux.HandleFunc("GET /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
		chirpId, err := uuid.Parse(r.PathValue("chirpID"))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		dbChirp, err := dbqueries.GetChirp(r.Context(), chirpId)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(err.Error()))
			return
		}
		chirp := MapDbChirpToChirp(dbChirp)
		response, err := json.Marshal(chirp)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(response)
	})

	serveMux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		type loginRequest struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		params := loginRequest{}
		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&params)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		dbUser, err := dbqueries.GetUserByEmail(r.Context(), params.Email)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Incorrect email or password"))
			return
		}
		isPasswordMatched, err := auth.CheckPasswordHash(params.Password, dbUser.HashedPassword)
		if err != nil || !isPasswordMatched {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Incorrect email or password"))
			return
		}
		user := MapDbUserToUser(dbUser)
		loggedUser := LoggedUser { User: user, }
		tokenString, err := auth.MakeJWT(dbUser.ID, cfg.tokenSecret, 1*time.Hour)
		loggedUser.Token = tokenString
		refreshToken := auth.MakeRefreshToken()
		loggedUser.RefreshToken = refreshToken
		createRefreshTokenParams := database.CreateRefreshTokenParams{}
		createRefreshTokenParams.Token = refreshToken
		createRefreshTokenParams.UserID = loggedUser.ID
		createRefreshTokenParams.ExpiresAt = time.Now().Add(60*time.Hour)
		err = dbqueries.CreateRefreshToken(r.Context(), createRefreshTokenParams)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		response, err := json.Marshal(loggedUser)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(response)
	})

	serveMux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		refreshToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error()))
			return
		}
		dbRefreshToken, err := dbqueries.RefreshTokenExists(r.Context(), refreshToken)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error()))
			return
		}
		isRevoked := dbRefreshToken.RevokedAt.Valid 
		isExpired := dbRefreshToken.ExpiresAt.Before(time.Now())
		if isRevoked || isExpired {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("refresh token revoked or expired"))
			return
		}
		tokenString, err := auth.MakeJWT(dbRefreshToken.UserID, cfg.tokenSecret, 1*time.Hour)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		response, err := json.Marshal(map[string]string{"token": tokenString})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(response)
	})

	serveMux.HandleFunc("POST /api/revoke", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		refreshToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error()))
			return
		}
		err = dbqueries.RevokeRereshToken(r.Context(), refreshToken)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	log.Fatal(server.ListenAndServe())
}

func cleanBody(body string) string {
	re := regexp.MustCompile(`(?i)\b(kerfuffle|sharbert|fornax)(\s|$)`)
	body = strings.Join(re.Split(body, -1), "**** ")
	return body
}

func (cfg *apiConfig) middlewareHitsIncrementer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.hits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func getMetricsPage(hits int32) string {
	return fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, hits)
}
