package main

/*
import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/elyseeMB/urlShortener/internal/adapters/functions/generate"
)

type Response struct {
	Name string `json:"name"`
}

func main() {

	home := func(w http.ResponseWriter, r *http.Request) {
		resp := Response{
			Name: r.URL.Path,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	http.HandleFunc("/", home)

	handler := generate.Main().CreateShortLink(context.TODO())

	http.HandleFunc("/short", handler)

	log.Fatal(http.ListenAndServe(":8080", nil))
} */
