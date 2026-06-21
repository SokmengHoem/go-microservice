package domain

import "context"

type MessageRepository interface {
	Create(ctx context.Context, input CreateMessageInput) (*Message, error)
	Get(ctx context.Context, id string) (*Message, error)
	ListByConversation(ctx context.Context, conversationID string) ([]Message, error)
	Update(ctx context.Context, input UpdateMessageInput) (*Message, error)
	Delete(ctx context.Context, id string) error
}
