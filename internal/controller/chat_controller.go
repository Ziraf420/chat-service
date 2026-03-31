package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"chat-service/internal/models"
	"chat-service/internal/service"
	"chat-service/internal/utils" // Pastikan copy utils dari shop-service
)

type ChatController struct {
	svc service.ChatService
}

func NewChatController(svc service.ChatService) *ChatController {
	return &ChatController{svc: svc}
}

// API untuk kirim chat
func (c *ChatController) SendMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	authHeader := r.Header.Get("Authorization")

	senderID, err := utils.ValidateTokenViaAPI(authHeader)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{"status": false, "message": "Unauthorized"})
		return
	}

	var req models.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"status": false, "message": "Format salah"})
		return
	}

	newMsg, err := c.svc.SendMessage(req, senderID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{"status": false, "message": "Gagal kirim pesan"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": true, "data": newMsg})
}

// API untuk ambil history chat dengan seseorang
func (c *ChatController) GetHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	authHeader := r.Header.Get("Authorization")

	currentUserID, err := utils.ValidateTokenViaAPI(authHeader)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Ambil targetUserID dari URL (misal: /api/chat/history/user_pembeli_02)
	targetUserID := strings.TrimPrefix(r.URL.Path, "/api/chat/history/")
	if targetUserID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	messages, err := c.svc.GetChatHistory(currentUserID, targetUserID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": true, "data": messages})
}
