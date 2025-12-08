package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"test/internal/model"
	service "test/internal/service/apiserver"
)

func CheckHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	urls := &model.Req{}

	if err := json.Unmarshal(body, urls); err != nil {
		http.Error(w, "Error parsing request body", http.StatusBadRequest)
		return
	}

	if _, err := service.CheckDomains(ctx, urls); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("error checking domains", slog.Any("error", err))
		return
	}

	w.WriteHeader(http.StatusOK)
}
