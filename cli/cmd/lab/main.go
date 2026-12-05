// Command lab is the DevOps lab CLI.
package main

import (
	"fmt"
	"os"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/commands"
)

func main() {
	if err := commands.New().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
