package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidMessage      = errors.New("message is invalid")
	ErrMessageNotFound     = errors.New("message not found")
	ErrConversationIDEmpty = errors.New("conversationID is required")
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationID"`
	SenderID       string    `json:"senderID"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type CreateMessageInput struct {
	ConversationID string
	SenderID       string
	Content        string
}

type UpdateMessageInput struct {
	ID      string
	Content string
}
