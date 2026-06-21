package config

import commonconfig "github.com/learnyoutube/white-label-chat/pkg/common/config"

type Config struct {
	RpcConfig commonconfig.RPC       `mapstructure:"rpc"`
	Discovery commonconfig.Discovery `mapstructure:"discovery"`
	Database  commonconfig.Postgres  `mapstructure:"database"`
}
