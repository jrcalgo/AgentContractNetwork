package main

import (
	"os"

	"github.com/jrcalgo/AgentContract/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
