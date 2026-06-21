package main

import (
	"fmt"
	"os"

	"github.com/learnyoutube/white-label-chat/pkg/common/cmd"
)

func main() {
	if err := cmd.NewMessageRpcCmd().Exec(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
