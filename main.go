package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
)

type apiConfig struct {
	hits atomic.Int32
}

func main(){
	cfg := new(apiConfig)
	serveMux := http.NewServeMux()
	server := http.Server{
		Handler: serveMux,
		Addr: ":8080",
	}

	indexHandler := cfg.middlewareHitsIncrementer(http.StripPrefix("/app", http.FileServer(new(http.Dir))))
	serveMux.Handle("/app/", indexHandler)

	serveMux.HandleFunc("GET /api/healthz", func (w http.ResponseWriter, r *http.Request) {
		r.Header.Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
})

	serveMux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		r.Header.Add("Content-Type", "text/html")
		w.WriteHeader(200)
		hits := cfg.hits.Load()
		body := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, hits)
		w.Write([]byte(body))

	})

	serveMux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		cfg.hits.Store(0)
		r.Header.Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
	})

	serveMux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		type parameters struct {
			Body string `json:"body"`
		}
		decoder := json.NewDecoder(r.Body)
		params := parameters{}
		err := decoder.Decode(&params)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Println("couldn't marshall json")
			return
		}
		if len(params.Body) > 140 {
			response, err := json.Marshal(map[string]string{"error": "Chirp is too long"})
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				log.Println("couldn't marshall json")
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			w.Write(response)
			return 
		}
		cleanedBody := cleanBody(params.Body)
		response, err := json.Marshal(map[string]string{"cleaned_body": cleanedBody})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Println("couldn't marshall json")
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(response)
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
