package models

import (
	"time"

	"gorm.io/gorm"
)

type Message struct {
	ID         string         `json:"id" gorm:"primaryKey"`
	SenderID   string         `json:"sender_id"`
	ReceiverID string         `json:"receiver_id"`
	Text       string         `json:"text"`
	IsOffer    bool           `json:"is_offer"` // true jika ini adalah link penawaran
	OfferID    string         `json:"offer_id"` // ID Penawaran (misal: OFR-123), kosong jika chat biasa
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

type SendMessageRequest struct {
	ReceiverID string `json:"receiver_id"`
	Text       string `json:"text"`
	IsOffer    bool   `json:"is_offer"`
	OfferID    string `json:"offer_id"`
}
