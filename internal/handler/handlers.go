package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	log.Println("Request: ", r.Body)
	if r.Method != http.MethodGet {
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}

	var resp struct {
		Text string `json:"text"`
	}

	resp.Text = "OK"

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(&resp); err != nil {
		http.Error(w, "Encode error", http.StatusInternalServerError)
		return
	}

}

func (h *Handler) AuthHanlder(w http.ResponseWriter, r *http.Request) {

}
