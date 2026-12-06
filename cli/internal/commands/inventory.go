package commands

import (
	"os"
	"os/exec"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/spf13/cobra"
)

func newInventory() *cobra.Command {
	return &cobra.Command{
		Use:   "inventory [ARGS...]",
		Short: "Show the inventory graph; extra arguments go to ansible-inventory",
		// Everything after the command goes to ansible-inventory.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := os.Getwd()
			if err != nil {
				return err
			}
			env := compose.Env{Root: root, In: cmd.InOrStdin(), Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), LookPath: exec.LookPath}
			return compose.RunForge(env, "ansible-inventory", append([]string{"-i", "inventory/lab/hosts.yml", "--graph"}, args...)...)
		},
	}
}
