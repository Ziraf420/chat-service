package repository

import (
	"chat-service/internal/models"

	"gorm.io/gorm"
)

type ChatRepository interface {
	SaveMessage(msg *models.Message) error
	GetMessagesBetweenUsers(user1, user2 string) ([]models.Message, error)
}

type chatRepoImpl struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepoImpl{db: db}
}

func (r *chatRepoImpl) SaveMessage(msg *models.Message) error {
	return r.db.Create(msg).Error
}

func (r *chatRepoImpl) GetMessagesBetweenUsers(user1, user2 string) ([]models.Message, error) {
	var messages []models.Message
	// Ambil riwayat chat antara dua orang, urutkan dari yang terlama ke terbaru
	err := r.db.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
		user1, user2, user2, user1).
		Order("created_at asc").
		Find(&messages).Error
	return messages, err
}
