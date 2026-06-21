package message

import (
	"context"

	messagepb "github.com/learnyoutube/white-label-chat/pkg/common/protocol/message"
	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"github.com/learnyoutube/white-label-chat/pkg/dbbuild"
	"google.golang.org/grpc"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	structpb "google.golang.org/protobuf/types/known/structpb"
	"gorm.io/gorm"
)

type messageServer struct {
	messagepb.UnimplementedMessageServiceServer
	db *gorm.DB
}

func Start(ctx context.Context, config *Config, client *startrpc.StaticDiscovery, server grpc.ServiceRegistrar) error {
	db, err := dbbuild.NewPostgres(ctx, config.Database)
	if err != nil {
		return err
	}
	messagepb.RegisterMessageServiceServer(server, &messageServer{db: db})
	return nil
}

func (s *messageServer) Ping(ctx context.Context, req *emptypb.Empty) (*structpb.Struct, error) {
	sqlDB, err := s.db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, err
	}

	return structpb.NewStruct(map[string]any{
		"service":  "message-rpc-service",
		"message":  "hello from message service",
		"database": "connected",
	})
}
