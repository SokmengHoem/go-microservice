package service

import (
	"context"
	"strings"

	"github.com/learnyoutube/white-label-chat/internal/message-rpc/domain"
)

type MessageService struct {
	repository domain.MessageRepository
}

func NewMessageService(repository domain.MessageRepository) *MessageService {
	return &MessageService{repository: repository}
}

func (s *MessageService) Create(ctx context.Context, input domain.CreateMessageInput) (*domain.Message, error) {
	input.ConversationID = strings.TrimSpace(input.ConversationID)
	input.SenderID = strings.TrimSpace(input.SenderID)
	input.Content = strings.TrimSpace(input.Content)
	if input.ConversationID == "" || input.SenderID == "" || input.Content == "" {
		return nil, domain.ErrInvalidMessage
	}
	return s.repository.Create(ctx, input)
}

func (s *MessageService) Get(ctx context.Context, id string) (*domain.Message, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, domain.ErrMessageNotFound
	}
	return s.repository.Get(ctx, id)
}

func (s *MessageService) ListByConversation(ctx context.Context, conversationID string) ([]domain.Message, error) {
	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return nil, domain.ErrConversationIDEmpty
	}
	return s.repository.ListByConversation(ctx, conversationID)
}

func (s *MessageService) Update(ctx context.Context, input domain.UpdateMessageInput) (*domain.Message, error) {
	input.ID = strings.TrimSpace(input.ID)
	input.Content = strings.TrimSpace(input.Content)
	if input.ID == "" || input.Content == "" {
		return nil, domain.ErrInvalidMessage
	}
	return s.repository.Update(ctx, input)
}

func (s *MessageService) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.ErrMessageNotFound
	}
	return s.repository.Delete(ctx, id)
}
