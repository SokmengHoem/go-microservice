package config

const (
	DefaultPath        = "config"
	EnvPrefix          = "WLCHAT"
	APICfgFileName     = "api-gateway.yml"
	AuthCfgFileName    = "auth-rpc.yml"
	UserCfgFileName    = "user-rpc.yml"
	MessageCfgFileName = "message-rpc.yml"
)

type API struct {
	ListenIP string `mapstructure:"listenIP"`
	Port     int    `mapstructure:"port"`
	Mode     string `mapstructure:"mode"`
}

type RPCTargets struct {
	Auth    string `mapstructure:"auth"`
	User    string `mapstructure:"user"`
	Message string `mapstructure:"message"`
}

type RPC struct {
	ListenIP     string `mapstructure:"listenIP"`
	RegisterIP   string `mapstructure:"registerIP"`
	Ports        []int  `mapstructure:"ports"`
	AutoSetPorts bool   `mapstructure:"autoSetPorts"`
}

type Discovery struct {
	Auth    string `mapstructure:"auth"`
	User    string `mapstructure:"user"`
	Message string `mapstructure:"message"`
}

type Postgres struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	SSLMode  string `mapstructure:"sslMode"`
}
