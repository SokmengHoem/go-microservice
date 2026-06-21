package startrpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"google.golang.org/grpc"
)

type StaticDiscovery struct {
	targets map[string]string
}

func NewStaticDiscovery(targets map[string]string) *StaticDiscovery {
	return &StaticDiscovery{targets: targets}
}

func (d *StaticDiscovery) GetConn(ctx context.Context, serviceName string) (*grpc.ClientConn, error) {
	target, ok := d.targets[serviceName]
	if !ok || target == "" {
		return nil, fmt.Errorf("service target not found: %s", serviceName)
	}
	return grpc.DialContext(ctx, target, grpc.WithInsecure())
}

func Start[T any](
	ctx context.Context,
	rpcConfig *config.RPC,
	discoveryConfig *config.Discovery,
	index int,
	rpcRegisterName string,
	appConfig T,
	rpcFn func(ctx context.Context, config T, client *StaticDiscovery, server grpc.ServiceRegistrar) error,
	options ...grpc.ServerOption,
) error {
	if rpcConfig.ListenIP == "" {
		rpcConfig.ListenIP = "0.0.0.0"
	}
	if len(rpcConfig.Ports) == 0 {
		rpcConfig.Ports = []int{0}
	}
	if index < 0 || index >= len(rpcConfig.Ports) {
		return fmt.Errorf("rpc port index out of range: %d", index)
	}

	port := rpcConfig.Ports[index]
	listener, err := net.Listen("tcp", net.JoinHostPort(rpcConfig.ListenIP, strconv.Itoa(port)))
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpc.NewServer(options...)
	client := NewStaticDiscovery(map[string]string{
		discoveryConfig.Auth:    net.JoinHostPort("127.0.0.1", "11001"),
		discoveryConfig.User:    net.JoinHostPort("127.0.0.1", "11002"),
		discoveryConfig.Message: net.JoinHostPort("127.0.0.1", "11003"),
	})

	if err := rpcFn(ctx, appConfig, client, server); err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("%s listening on %s\n", rpcRegisterName, listener.Addr().String())
		if err := server.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		done := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
			return nil
		case <-time.After(10 * time.Second):
			server.Stop()
			return ctx.Err()
		}
	case err := <-errCh:
		return err
	}
}
