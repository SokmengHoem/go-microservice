package cmd

import (
	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"github.com/spf13/cobra"
)

type RootCmd struct {
	*cobra.Command
	configPath string
	index      int
}

func NewRootCmd(name string) *RootCmd {
	root := &RootCmd{configPath: config.DefaultPath}
	root.Command = &cobra.Command{
		Use:   name,
		Short: "White label chat service",
	}
	root.PersistentFlags().StringVar(&root.configPath, "config_path", config.DefaultPath, "directory containing config files")
	root.PersistentFlags().IntVar(&root.index, "index", 0, "service instance index")
	return root
}

func (r *RootCmd) Execute() error {
	return r.Command.Execute()
}

func (r *RootCmd) Index() int {
	return r.index
}
