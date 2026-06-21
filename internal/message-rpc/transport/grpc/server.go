package grpc

import (
	"context"
	"time"

	"github.com/learnyoutube/white-label-chat/internal/message-rpc/domain"
	messageservice "github.com/learnyoutube/white-label-chat/internal/message-rpc/service"
	messagepb "github.com/learnyoutube/white-label-chat/pkg/common/protocol/message"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	messagepb.UnimplementedMessageServiceServer
	messageService *messageservice.MessageService
}

func NewServer(messageService *messageservice.MessageService) *Server {
	return &Server{messageService: messageService}
}

func (s *Server) Ping(ctx context.Context, req *emptypb.Empty) (*messagepb.PingResp, error) {
	return &messagepb.PingResp{
		Service:  "message-rpc-service",
		Message:  "hello from message service",
		Database: "connected",
	}, nil
}

func (s *Server) CreateMessage(ctx context.Context, req *messagepb.CreateMessageReq) (*messagepb.Message, error) {
	message, err := s.messageService.Create(ctx, domain.CreateMessageInput{
		ConversationID: req.GetConversationId(),
		SenderID:       req.GetSenderId(),
		Content:        req.GetContent(),
	})
	if err != nil {
		return nil, err
	}
	return messageToProto(message), nil
}

func (s *Server) GetMessage(ctx context.Context, req *messagepb.GetMessageReq) (*messagepb.Message, error) {
	message, err := s.messageService.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return messageToProto(message), nil
}

func (s *Server) ListMessages(ctx context.Context, req *messagepb.ListMessagesReq) (*messagepb.ListMessagesResp, error) {
	messages, err := s.messageService.ListByConversation(ctx, req.GetConversationId())
	if err != nil {
		return nil, err
	}

	items := make([]*messagepb.Message, 0, len(messages))
	for _, message := range messages {
		items = append(items, messageToProto(&message))
	}
	return &messagepb.ListMessagesResp{Items: items}, nil
}

func (s *Server) UpdateMessage(ctx context.Context, req *messagepb.UpdateMessageReq) (*messagepb.Message, error) {
	message, err := s.messageService.Update(ctx, domain.UpdateMessageInput{
		ID:      req.GetId(),
		Content: req.GetContent(),
	})
	if err != nil {
		return nil, err
	}
	return messageToProto(message), nil
}

func (s *Server) DeleteMessage(ctx context.Context, req *messagepb.DeleteMessageReq) (*messagepb.DeleteMessageResp, error) {
	if err := s.messageService.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &messagepb.DeleteMessageResp{Deleted: true}, nil
}

func messageToProto(message *domain.Message) *messagepb.Message {
	if message == nil {
		return nil
	}
	return &messagepb.Message{
		Id:             message.ID,
		ConversationId: message.ConversationID,
		SenderId:       message.SenderID,
		Content:        message.Content,
		CreatedAt:      timeToProto(message.CreatedAt),
		UpdatedAt:      timeToProto(message.UpdatedAt),
	}
}

func timeToProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
