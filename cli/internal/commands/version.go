package commands

import (
	"os"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/version"
	"github.com/spf13/cobra"
)

func newVersion() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the lab version",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// ./lab starts the CLI in the module folder.
			root, err := os.Getwd()
			if err != nil {
				return err
			}
			return version.Print(cmd.OutOrStdout(), root)
		},
	}
}
