package commands

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/doctor"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/module"
	"github.com/spf13/cobra"
)

func newDoctor() *cobra.Command {
	return forModule(&cobra.Command{
		Use:   "doctor",
		Short: "Check prerequisites and hardware tier",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return doctor.Run(cmd.OutOrStdout(), host())
		},
	}, func(m module.Module, env compose.Env) error {
		if err := doctor.Run(env.Out, host()); err != nil {
			return err
		}
		if err := doctor.Meets(host(), m.Tier); err != nil {
			return err
		}
		fmt.Fprintf(env.Out, "%s: this machine can run it\n", m.Name)
		return nil
	})
}

// host is the machine as doctor reads it.
func host() doctor.Host {
	return doctor.Host{
		OSRelease: func() (io.ReadCloser, error) { return os.Open("/etc/os-release") },
		LookPath:  exec.LookPath,
		Rootless: func() string {
			// A missing or failing podman just means no line.
			out, _ := exec.Command("podman", "info", "--format", "Rootless={{.Host.Security.Rootless}}").Output()
			return strings.TrimSpace(string(out))
		},
		MemInfo:  func() (io.ReadCloser, error) { return os.Open("/proc/meminfo") },
		CPUs:     runtime.NumCPU(),
		DiskFree: homeDiskFree,
		KVM:      openKVM,
		GPUs:     gpuVendors,
		Arch:     runtime.GOARCH,
		Getenv:   os.Getenv,
	}
}

// homeDiskFree is the space free to this user in the home directory, where
// rootless Podman stores images.
func homeDiskFree() (uint64, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return 0, err
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(home, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}

func openKVM() error {
	f, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return f.Close()
}

func gpuVendors() []string {
	vendors := map[string]string{"0x10de": "NVIDIA", "0x1002": "AMD", "0x8086": "Intel"}
	paths, _ := filepath.Glob("/sys/class/drm/card*/device/vendor")
	var names []string
	for _, path := range paths {
		id, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if name := vendors[strings.TrimSpace(string(id))]; name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}
