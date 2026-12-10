package commands

import (
	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/module"
	"github.com/spf13/cobra"
)

func newStatus() *cobra.Command {
	return forModule(&cobra.Command{
		Use:   "status",
		Short: "Show Compose service status",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := composeEnv(cmd)
			if err != nil {
				return err
			}
			ps, err := compose.Command(env, "ps")
			if err != nil {
				return err
			}
			return ps.Run()
		},
	}, func(m module.Module, env compose.Env) error {
		return m.Status(env, module.Real())
	})
}
