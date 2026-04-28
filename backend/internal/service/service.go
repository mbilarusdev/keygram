package service

import (
	"context"
	"errors"
	"keygram/internal/models"
	"keygram/internal/repository"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type ChatService struct {
	repo *repository.ChatRepository
}

func NewChatService(repo *repository.ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) CreateChat(ctx context.Context, req models.CreateChatRequest) (*models.Chat, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	return s.repo.CreateChat(ctx, req.Title, string(hash))
}

func (s *ChatService) JoinChat(ctx context.Context, req models.JoinChatRequest) (*models.Chat, error) {
	chat, err := s.repo.GetChatByTitle(ctx, req.Title)
	if err != nil {
		return nil, errors.New("chat not found")
	}
	err = bcrypt.CompareHashAndPassword([]byte(chat.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid password")
	}
	return chat, nil
}

func (s *ChatService) SubscribeChat(ctx context.Context, chatID string) *redis.PubSub {
	return s.repo.SubscribeChat(ctx, chatID)
}

func (s *ChatService) SendMessage(ctx context.Context, chatID, nickname, content string) (*models.Message, error) {
	msg, err := s.repo.SaveMessage(ctx, chatID, nickname, content)
	if err == nil {
		s.repo.PublishMessage(ctx, chatID, msg)
	}
	return msg, err
}

func (s *ChatService) GetHistory(ctx context.Context, chatID string, fromPTS int64) ([]models.Message, error) {
	return s.repo.GetMessagesFromPTS(ctx, chatID, fromPTS)
}
