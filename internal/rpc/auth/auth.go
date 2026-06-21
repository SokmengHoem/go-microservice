package auth

import (
	"context"

	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"google.golang.org/grpc"
)

func Start(ctx context.Context, config *Config, client *startrpc.StaticDiscovery, server grpc.ServiceRegistrar) error {
	// Register auth protobuf server here, for example:
	// authpb.RegisterAuthServiceServer(server, NewServer(config))
	return nil
}
