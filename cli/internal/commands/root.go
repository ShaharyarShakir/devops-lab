// Package commands defines the lab command tree.
package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

const helpHint = "run 'lab --help' to see what is available"

// New returns the root command for args, the command line without the program
// name. Add each ported command here.
func New(args ...string) *cobra.Command {
	root := &cobra.Command{
		Use:   "lab",
		Short: "Local DevOps lab",
		Long: "Local DevOps lab.\n\n" +
			"The Go CLI is being ported from the Bash ./lab one command at a time.\n" +
			"Use ./lab for everything that is not listed here.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command %q; %s", args[0], helpHint)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		// main prints errors once, without the usage text.
		SilenceErrors:     true,
		SilenceUsage:      true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return fmt.Errorf("%w; %s", err, helpHint)
	})
	root.AddCommand(newDoctor(), newRegenerateInventory(), newRemoveHost(), newAddHost(), newHosts(), newInventory(), newUp(), newStudio(), newShell(), newPing(), newFacts(), newPlay(), newDown(), newReset(), newStatus(), newVersion())
	invoked := ""
	if len(args) > 0 {
		invoked = args[0]
	}
	root.AddCommand(passthroughCommands(invoked)...)
	root.SetArgs(append([]string{}, args...)) // nil would mean os.Args
	return root
}
