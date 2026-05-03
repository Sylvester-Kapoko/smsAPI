package sms

import (
	"encoding/json"
	"net/http"
	"github.com/Sylvester-Kapoko/smsAPI/internal/config"
)

type Handler struct {
	sender Sender
}

// BulkSend handles bulk SMS requests
func (h *Handler) BulkSend(w http.ResponseWriter, r *http.Request) {
    // === Feature Flag Protection ===
    if !config.BulkSMS_enabled() {
        http.Error(w, "Bulk SMS feature is currently disabled by administrator.", http.StatusForbidden)
        return
    }

func NewHandler(s Sender) *Handler {
	return &Handler{sender: s}
}

func (h *Handler) SendSMS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To      string `json:"to"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := h.sender.Send(Message{
		To:      req.To,
		Content: req.Message,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
}
