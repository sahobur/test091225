package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

func CheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		slog.Error("method not allowed", slog.String("method", r.Method))
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusInternalServerError)
		return
	}

	defer r.Body.Close()
	fmt.Println(string(body))

	type Req struct {
		Links []string `json:"links"`
	}

	urls := &Req{}

	if err := json.Unmarshal(body, urls); err != nil {
		http.Error(w, "Error parsing request body", http.StatusBadRequest)
		return
	}

	for _, url := range urls.Links {
		fmt.Println(url)
	}
}
