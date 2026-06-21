package rpcli

import (
	"context"

	messagepb "github.com/learnyoutube/white-label-chat/pkg/common/protocol/message"
	"google.golang.org/grpc"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	structpb "google.golang.org/protobuf/types/known/structpb"
)

func NewMessageClient(cc grpc.ClientConnInterface) *MessageClient {
	return &MessageClient{MessageServiceClient: messagepb.NewMessageServiceClient(cc)}
}

type MessageClient struct {
	messagepb.MessageServiceClient
}

func (c *MessageClient) Ping(ctx context.Context) (*structpb.Struct, error) {
	return c.MessageServiceClient.Ping(ctx, &emptypb.Empty{})
}
