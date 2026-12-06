package commands

import (
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/doctor"
	"github.com/spf13/cobra"
)

func newDoctor() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check prerequisites",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return doctor.Run(cmd.OutOrStdout(), doctor.Host{
				OSRelease: func() (io.ReadCloser, error) { return os.Open("/etc/os-release") },
				LookPath:  exec.LookPath,
				Rootless: func() string {
					// A missing or failing podman just means no line.
					out, _ := exec.Command("podman", "info", "--format", "Rootless={{.Host.Security.Rootless}}").Output()
					return strings.TrimSpace(string(out))
				},
			})
		},
	}
}
