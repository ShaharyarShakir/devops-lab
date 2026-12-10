package commands

import (
	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/spf13/cobra"
)

func newDown() *cobra.Command {
	return newTeardown("down", "Remove lab containers and network; keep volumes and keys", compose.Down)
}

func newReset() *cobra.Command {
	return newTeardown("reset", "Tear down the lab and delete the lab SSH key", compose.Reset)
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
