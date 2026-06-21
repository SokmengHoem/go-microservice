package message

import (
	"context"

	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"google.golang.org/grpc"
)

func Start(ctx context.Context, config *Config, client *startrpc.StaticDiscovery, server grpc.ServiceRegistrar) error {
	// Register message protobuf server here.
	return nil
}
