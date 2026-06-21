package message

import "github.com/learnyoutube/white-label-chat/pkg/common/config"

type Config struct {
	RpcConfig config.RPC       `mapstructure:"rpc"`
	Discovery config.Discovery `mapstructure:"discovery"`
	Database  config.Postgres  `mapstructure:"database"`
}
