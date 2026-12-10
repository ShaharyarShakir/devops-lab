package commands

import (
	"os"
	"os/exec"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/spf13/cobra"
)

// composeEnv is the machine as a command sees it; ./lab starts the CLI in the
// module folder.
func composeEnv(cmd *cobra.Command) (compose.Env, error) {
	root, err := os.Getwd()
	if err != nil {
		return compose.Env{}, err
	}
	return compose.Env{Root: root, In: cmd.InOrStdin(), Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), LookPath: exec.LookPath}, nil
}
