package commands

import (
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/module"
	"github.com/spf13/cobra"
)

func newDown() *cobra.Command {
	cmd := newTeardown("down", "Remove lab containers and network; keep volumes and keys", compose.Down)
	return forModule(cmd, module.Module.Down)
}

// newReset resets the lab, or one exercise if the argument has a "/", as every
// exercise ID does. Other arguments are ignored, as the Bash command did.
func newReset() *cobra.Command {
	cmd := newTeardown("reset", "Tear down the lab and delete the lab SSH key", compose.Reset)
	forModule(cmd, module.Module.Reset)
	cmd.Use = "reset [MODULE|EXERCISE]"
	teardown := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 && strings.Contains(args[0], "/") {
			return resetExercise(cmd, args[0])
		}
		return teardown(cmd, args)
	}
	return cmd
}

func newTeardown(use, short string, action func(compose.Env) error) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := composeEnv(cmd)
			if err != nil {
				return err
			}
			return action(env)
		},
	}
}
