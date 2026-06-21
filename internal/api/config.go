package api

import "github.com/learnyoutube/white-label-chat/pkg/common/config"

type Config struct {
	API        config.API        `mapstructure:"api"`
	RPCTargets config.RPCTargets `mapstructure:"rpcTargets"`
}
