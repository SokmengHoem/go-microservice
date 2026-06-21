package cmd

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/learnyoutube/white-label-chat/internal/api"
	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"github.com/spf13/cobra"
)

type ApiCmd struct {
	*RootCmd
	apiConfig *api.Config
}

func NewApiCmd() *ApiCmd {
	apiConfig := &api.Config{}
	ret := &ApiCmd{apiConfig: apiConfig}
	ret.RootCmd = NewRootCmd("api-gateway")
	ret.Command.RunE = func(cmd *cobra.Command, args []string) error {
		if err := config.Load(ret.configPath, config.APICfgFileName, config.EnvPrefix, apiConfig); err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		return api.Start(ctx, apiConfig)
	}
	return ret
}

func (a *ApiCmd) Exec() error {
	return a.Execute()
}
