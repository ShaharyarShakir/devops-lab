package commands

import (
	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/lifecycle"
	"github.com/spf13/cobra"
)

func newUp() *cobra.Command {
	return forModule(lifecycleCommand("up", "Build and start managed hosts", lifecycle.Up), startModule)
}

func newStudio() *cobra.Command {
	return lifecycleCommand("studio", "Start the hosts and browser-based VS Code", lifecycle.Studio)
}

func lifecycleCommand(use, short string, run func(compose.Env) error) *cobra.Command {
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
			return run(env)
		},
	}
}
