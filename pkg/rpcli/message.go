package rpcli

import (
	"context"

	messagepb "github.com/learnyoutube/white-label-chat/pkg/common/protocol/message"
	"google.golang.org/grpc"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

func NewMessageClient(cc grpc.ClientConnInterface) *MessageClient {
	return &MessageClient{MessageServiceClient: messagepb.NewMessageServiceClient(cc)}
}

type MessageClient struct {
	messagepb.MessageServiceClient
}

func (c *MessageClient) Ping(ctx context.Context) (*messagepb.PingResp, error) {
	return c.MessageServiceClient.Ping(ctx, &emptypb.Empty{})
}

func (c *MessageClient) Create(ctx context.Context, conversationID string, senderID string, content string) (*messagepb.Message, error) {
	return c.MessageServiceClient.CreateMessage(ctx, &messagepb.CreateMessageReq{
		ConversationId: conversationID,
		SenderId:       senderID,
		Content:        content,
	})
}

func (c *MessageClient) Get(ctx context.Context, id string) (*messagepb.Message, error) {
	return c.MessageServiceClient.GetMessage(ctx, &messagepb.GetMessageReq{Id: id})
}

func (c *MessageClient) List(ctx context.Context, conversationID string) (*messagepb.ListMessagesResp, error) {
	return c.MessageServiceClient.ListMessages(ctx, &messagepb.ListMessagesReq{ConversationId: conversationID})
}

func (c *MessageClient) Update(ctx context.Context, id string, content string) (*messagepb.Message, error) {
	return c.MessageServiceClient.UpdateMessage(ctx, &messagepb.UpdateMessageReq{
		Id:      id,
		Content: content,
	})
}

func (c *MessageClient) Delete(ctx context.Context, id string) (*messagepb.DeleteMessageResp, error) {
	return c.MessageServiceClient.DeleteMessage(ctx, &messagepb.DeleteMessageReq{Id: id})
}
