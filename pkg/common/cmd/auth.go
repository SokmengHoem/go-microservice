package cmd

import (
	"context"
	"os/signal"
	"syscall"

	rpcauth "github.com/learnyoutube/white-label-chat/internal/rpc/auth"
	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"github.com/spf13/cobra"
)

type AuthRpcCmd struct {
	*RootCmd
	authConfig *rpcauth.Config
}

func NewAuthRpcCmd() *AuthRpcCmd {
	authConfig := &rpcauth.Config{}
	ret := &AuthRpcCmd{authConfig: authConfig}
	ret.RootCmd = NewRootCmd("auth-rpc")
	ret.Command.RunE = func(cmd *cobra.Command, args []string) error {
		if err := config.Load(ret.configPath, config.AuthCfgFileName, config.EnvPrefix, authConfig); err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		return startrpc.Start(ctx, &authConfig.RpcConfig, &authConfig.Discovery, ret.Index(), authConfig.Discovery.Auth, authConfig, rpcauth.Start)
	}
	return ret
}

func (a *AuthRpcCmd) Exec() error {
	return a.Execute()
}
