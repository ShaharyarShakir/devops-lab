// Command lab is the DevOps lab CLI.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/commands"
)

func main() {
	err := commands.New(os.Args[1:]...).Execute()
	if err == nil {
		return
	}
	// A tool we ran has already reported its own failure; pass its status on.
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		os.Exit(exit.ExitCode())
	}
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
