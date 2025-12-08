package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"test/internal/model"
	"test/internal/service"
)

type handler struct {
	srv service.ApiServer
}

func NewHandler(srv service.ApiServer) handler {
	return handler{srv: srv}
}

func (h handler) CheckHandler(w http.ResponseWriter, r *http.Request) {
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

	urls := &model.Req{}

	if err := json.Unmarshal(body, urls); err != nil {
		http.Error(w, "Error parsing request body", http.StatusBadRequest)
		return
	}

	resp, err := h.srv.CheckDomains(ctx, urls)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("error checking domains", slog.Any("error", err))
		return
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("error marshalling response", slog.Any("error", err))
		return

	}

	w.WriteHeader(http.StatusOK)
	w.Write(respData)
}

func (h handler) ReportsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if r.Method != http.MethodGet {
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

	getReports := &model.GetReports{}

	if err := json.Unmarshal(body, getReports); err != nil {
		http.Error(w, "Error parsing request body", http.StatusBadRequest)
		return
	}

	resp, err := h.srv.GetReports(ctx, getReports)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("get reports", slog.Any("error", err))
		return
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("marshalling report response", slog.Any("error", err))
		return

	}

	w.Write(respData)
	w.WriteHeader(http.StatusOK)
}
