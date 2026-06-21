package messagerpc

import (
	"context"

	messageconfig "github.com/learnyoutube/white-label-chat/internal/message-rpc/config"
	messagerepository "github.com/learnyoutube/white-label-chat/internal/message-rpc/repository"
	messageservice "github.com/learnyoutube/white-label-chat/internal/message-rpc/service"
	messagegrpc "github.com/learnyoutube/white-label-chat/internal/message-rpc/transport/grpc"
	messagepb "github.com/learnyoutube/white-label-chat/pkg/common/protocol/message"
	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"github.com/learnyoutube/white-label-chat/pkg/dbbuild"
	"google.golang.org/grpc"
)

func Start(ctx context.Context, config *messageconfig.Config, client *startrpc.StaticDiscovery, server grpc.ServiceRegistrar) error {
	db, err := dbbuild.NewPostgres(ctx, config.Database)
	if err != nil {
		return err
	}

	repository := messagerepository.NewGormMessageRepository(db)
	if err := repository.AutoMigrate(ctx); err != nil {
		return err
	}

	service := messageservice.NewMessageService(repository)
	messagepb.RegisterMessageServiceServer(server, messagegrpc.NewServer(service))
	return nil
}
