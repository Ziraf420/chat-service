package service

import (
	"chat-service/internal/models"
	"chat-service/internal/repository"
	"fmt"
	"time"
)

type ChatService interface {
	SendMessage(req models.SendMessageRequest, senderID string) (models.Message, error)
	GetChatHistory(currentUserID, targetUserID string) ([]models.Message, error)
}

type chatServiceImpl struct {
	repo repository.ChatRepository
}

func NewChatService(repo repository.ChatRepository) ChatService {
	return &chatServiceImpl{repo: repo}
}

func (s *chatServiceImpl) SendMessage(req models.SendMessageRequest, senderID string) (models.Message, error) {
	msg := models.Message{
		ID:         fmt.Sprintf("MSG-%d", time.Now().UnixNano()),
		SenderID:   senderID,
		ReceiverID: req.ReceiverID,
		Text:       req.Text,
		IsOffer:    req.IsOffer,
		OfferID:    req.OfferID,
		CreatedAt:  time.Now(),
	}

	err := s.repo.SaveMessage(&msg)
	return msg, err
}

func (s *chatServiceImpl) GetChatHistory(currentUserID, targetUserID string) ([]models.Message, error) {
	return s.repo.GetMessagesBetweenUsers(currentUserID, targetUserID)
}
