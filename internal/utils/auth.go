package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Struct untuk menangkap response JSON dari API Utama (superappapi)
// Pastikan field "id" sesuai dengan format JSON balikan API kamu ya!
type UserDataResponse struct {
	Status bool `json:"status"`
	Data   struct {
		ID string `json:"id"` // ID User dari database utama
	} `json:"data"`
}

// ValidateTokenViaAPI memvalidasi token JWT ke API Utama dan mengembalikan User ID dinamis
func ValidateTokenViaAPI(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("header authorization kosong")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", errors.New("format token tidak valid, gunakan 'Bearer <token>'")
	}

	tokenString := parts[1]

	// Endpoint API Utama kamu
	url := fmt.Sprintf("https://superappapi.icode.id/user/data/%s", tokenString)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", errors.New("gagal membuat request ke API Utama")
	}

	req.Header.Set("Authorization", authHeader)

	// Set timeout agar microservice tidak hang kalau API Utama lagi down
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("gagal menghubungi server autentikasi utama")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token ditolak oleh API Utama, status code: %d", resp.StatusCode)
	}

	// Decode body untuk mengambil User ID
	var userData UserDataResponse
	if err := json.NewDecoder(resp.Body).Decode(&userData); err != nil {
		return "", errors.New("gagal membaca data user dari API Utama")
	}

	if userData.Data.ID == "" {
		return "", errors.New("user ID tidak ditemukan dalam response API")
	}

	// Kembalikan User ID secara dinamis
	return userData.Data.ID, nil
}
