package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/learnyoutube/white-label-chat/internal/message-rpc/domain"
	"gorm.io/gorm"
)

type MessageModel struct {
	ID             string `gorm:"primaryKey;size:64"`
	ConversationID string `gorm:"index;size:64;not null"`
	SenderID       string `gorm:"size:64;not null"`
	Content        string `gorm:"type:text;not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (MessageModel) TableName() string {
	return "messages"
}

type GormMessageRepository struct {
	db *gorm.DB
}

func NewGormMessageRepository(db *gorm.DB) *GormMessageRepository {
	return &GormMessageRepository{db: db}
}

func (r *GormMessageRepository) AutoMigrate(ctx context.Context) error {
	return r.db.WithContext(ctx).AutoMigrate(&MessageModel{})
}

func (r *GormMessageRepository) Create(ctx context.Context, input domain.CreateMessageInput) (*domain.Message, error) {
	now := time.Now().UTC()
	model := MessageModel{
		ID:             fmt.Sprintf("msg-%d", now.UnixNano()),
		ConversationID: input.ConversationID,
		SenderID:       input.SenderID,
		Content:        input.Content,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return nil, err
	}
	return toDomain(model), nil
}

func (r *GormMessageRepository) Get(ctx context.Context, id string) (*domain.Message, error) {
	var model MessageModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrMessageNotFound
		}
		return nil, err
	}
	return toDomain(model), nil
}

func (r *GormMessageRepository) ListByConversation(ctx context.Context, conversationID string) ([]domain.Message, error) {
	var models []MessageModel
	if err := r.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Order("created_at asc").
		Find(&models).Error; err != nil {
		return nil, err
	}

	messages := make([]domain.Message, 0, len(models))
	for _, model := range models {
		messages = append(messages, *toDomain(model))
	}
	return messages, nil
}

func (r *GormMessageRepository) Update(ctx context.Context, input domain.UpdateMessageInput) (*domain.Message, error) {
	var model MessageModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", input.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrMessageNotFound
		}
		return nil, err
	}

	model.Content = input.Content
	model.UpdatedAt = time.Now().UTC()
	if err := r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return nil, err
	}
	return toDomain(model), nil
}

func (r *GormMessageRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&MessageModel{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrMessageNotFound
	}
	return nil
}

func toDomain(model MessageModel) *domain.Message {
	return &domain.Message{
		ID:             model.ID,
		ConversationID: model.ConversationID,
		SenderID:       model.SenderID,
		Content:        model.Content,
		CreatedAt:      model.CreatedAt,
		UpdatedAt:      model.UpdatedAt,
	}
}
