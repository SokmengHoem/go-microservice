package cmd

import (
	"context"
	"os/signal"
	"syscall"

	rpcuser "github.com/learnyoutube/white-label-chat/internal/rpc/user"
	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"github.com/spf13/cobra"
)

type UserRpcCmd struct {
	*RootCmd
	userConfig *rpcuser.Config
}

func NewUserRpcCmd() *UserRpcCmd {
	userConfig := &rpcuser.Config{}
	ret := &UserRpcCmd{userConfig: userConfig}
	ret.RootCmd = NewRootCmd("user-rpc")
	ret.Command.RunE = func(cmd *cobra.Command, args []string) error {
		if err := config.Load(ret.configPath, config.UserCfgFileName, config.EnvPrefix, userConfig); err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		return startrpc.Start(ctx, &userConfig.RpcConfig, &userConfig.Discovery, ret.Index(), userConfig.Discovery.User, userConfig, rpcuser.Start)
	}
	return ret
}

func (u *UserRpcCmd) Exec() error {
	return u.Execute()
}
