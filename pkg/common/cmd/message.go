package cmd

import (
	"context"
	"os/signal"
	"syscall"

	rpcmessage "github.com/learnyoutube/white-label-chat/internal/rpc/message"
	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"github.com/learnyoutube/white-label-chat/pkg/common/startrpc"
	"github.com/spf13/cobra"
)

type MessageRpcCmd struct {
	*RootCmd
	messageConfig *rpcmessage.Config
}

func NewMessageRpcCmd() *MessageRpcCmd {
	messageConfig := &rpcmessage.Config{}
	ret := &MessageRpcCmd{messageConfig: messageConfig}
	ret.RootCmd = NewRootCmd("message-rpc")
	ret.Command.RunE = func(cmd *cobra.Command, args []string) error {
		if err := config.Load(ret.configPath, config.MessageCfgFileName, config.EnvPrefix, messageConfig); err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		return startrpc.Start(ctx, &messageConfig.RpcConfig, &messageConfig.Discovery, ret.Index(), messageConfig.Discovery.Message, messageConfig, rpcmessage.Start)
	}
	return ret
}

func (m *MessageRpcCmd) Exec() error {
	return m.Execute()
}
