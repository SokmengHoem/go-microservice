package config

import (
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

func Load(configDirectory string, configFileName string, envPrefix string, config any) error {
	v := viper.New()
	v.SetConfigFile(filepath.Join(configDirectory, configFileName))
	v.SetEnvPrefix(envPrefix)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		return err
	}
	return v.Unmarshal(config)
}
