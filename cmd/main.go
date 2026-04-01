package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// --- STRUKTUR DATA ---
type ChatMessage struct {
	ID         string `json:"id"`
	SenderID   string `json:"senderId"`
	SenderName string `json:"senderName"`
	Text       string `json:"text"`
	OfferID    string `json:"offerId,omitempty"`
	GroupID    string `json:"groupId"`
	Timestamp  string `json:"timestamp"`
}

type OfferRequest struct {
	ProductID     string  `json:"productId"`
	TargetBuyerID string  `json:"targetBuyerId"`
	SpecialPrice  float64 `json:"specialPrice"`
	Qty           int     `json:"qty"`
}

// --- WEBSOCKET CONFIG ---
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Izinkan semua origin (CORS)
}

// Hub untuk menyimpan semua client yang terkoneksi
type ClientHub struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

var hub = ClientHub{
	clients: make(map[*websocket.Conn]bool),
}

func main() {
	r := gin.Default()

	// 1. Endpoint WebSocket untuk Chat
	r.GET("/ws/chat", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			fmt.Println("Gagal upgrade ke WS:", err)
			return
		}

		// Daftarkan client
		hub.mu.Lock()
		hub.clients[conn] = true
		hub.mu.Unlock()

		defer func() {
			hub.mu.Lock()
			delete(hub.clients, conn)
			hub.mu.Unlock()
			conn.Close()
		}()

		// Dengarkan pesan masuk dari Flutter
		for {
			var msg ChatMessage
			err := conn.ReadJSON(&msg)
			if err != nil {
				break
			}

			// Broadcast pesan ke SEMUA client yang terhubung (bisa difilter by GroupID nanti)
			hub.mu.Lock()
			for client := range hub.clients {
				err := client.WriteJSON(msg)
				if err != nil {
					client.Close()
					delete(hub.clients, client)
				}
			}
			hub.mu.Unlock()
		}
	})

	// 2. Endpoint REST API untuk Create Special Offer
	r.POST("/api/offers", func(c *gin.Context) {
		var req OfferRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Simulasi simpan ke database dan generate Offer ID (Contoh: OFF-12345)
		offerID := fmt.Sprintf("OFF-%d", time.Now().Unix())

		// Berikan respon Offer ID ke Flutter
		c.JSON(http.StatusOK, gin.H{
			"message": "Offer created successfully",
			"offerId": offerID,
		})
	})

	fmt.Println("Server Golang jalan di http://localhost:8080")
	r.Run(":8080")
}
