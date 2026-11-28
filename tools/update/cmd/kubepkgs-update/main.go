package main

import (
	"errors"
	"os"

	"github.com/unmango/kubepkgs/tools/update/internal/cli"
)

func main() {
	if err := cli.Execute(); errors.Is(err, cli.ErrUnbuildable) {
		os.Exit(3)
	} else if err != nil {
		os.Exit(1)
	}
}
