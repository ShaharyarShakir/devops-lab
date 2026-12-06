package commands

import (
	"fmt"
	"os"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/generate"
	"github.com/spf13/cobra"
)

func newRegenerateInventory() *cobra.Command {
	return &cobra.Command{
		Use:   "regenerate-inventory",
		Short: "Regenerate inventories and compose.yml from the host configuration",
		Long: "Regenerate inventories and compose.yml from .lab/config/hosts.yml.\n\n" +
			"Run it in the module folder; ./lab does that for you.",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := os.Getwd()
			if err != nil {
				return err
			}
			if err := generate.All(root); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Inventories regenerated from host configuration.")
			return nil
		},
	}
}
