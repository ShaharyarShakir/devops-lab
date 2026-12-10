// Package commands defines the lab command tree.
package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

const helpHint = "run './lab help' to see what is available"

// New returns the root command for args, the command line without the program
// name. Add each ported command here.
func New(args ...string) *cobra.Command {
	root := &cobra.Command{
		Use:   "lab",
		Short: "Local DevOps lab",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return unknown(cmd, "unknown command: "+args[0])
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
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		if cmd == cmd.Root() {
			return unknown(cmd, err.Error())
		}
		return fmt.Errorf("%w; %s", err, helpHint)
	})
	root.AddCommand(newDoctor(), newRegenerateInventory(), newRemoveHost(), newAddHost(), newHosts(), newInventory(), newUp(), newStudio(), newShell(), newPing(), newFacts(), newPlay(), newDown(), newReset(), newStatus(), newVersion(), newList(), newVerify(), newHint(), newWatch())
	setHelp(root)
	invoked := ""
	if len(args) > 0 {
		invoked = args[0]
	}
	root.AddCommand(passthroughCommands(invoked)...)
	root.SetArgs(append([]string{}, args...)) // nil would mean os.Args
	return root
}
