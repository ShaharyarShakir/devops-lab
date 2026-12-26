package commands

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/doctor"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/module"
	"github.com/spf13/cobra"
)

// ansible is the module the commands act on without a name. It has no manifest
// yet, so the earlier code runs it.
const ansible = "ansible"

// forModule makes the first argument of cmd name a module. Without one, or
// with "ansible" or a flag, cmd does what it always did. An unknown name is an
// error, so that a typo never resets the Ansible lab.
func forModule(cmd *cobra.Command, action func(module.Module, compose.Env) error) *cobra.Command {
	original := cmd.RunE
	cmd.Use += " [MODULE]"
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 || args[0] == ansible || strings.HasPrefix(args[0], "-") {
			return original(cmd, args)
		}
		m, env, err := loadModule(cmd, args[0])
		if err != nil {
			return err
		}
		return action(m, env)
	}
	return cmd
}

func loadModule(cmd *cobra.Command, name string) (module.Module, compose.Env, error) {
	repo, err := repoRoot()
	if err != nil {
		return module.Module{}, compose.Env{}, err
	}
	m, found, err := module.Load(repo, name)
	if err != nil {
		return m, compose.Env{}, err
	}
	if !found {
		return m, compose.Env{}, fmt.Errorf("no module %q in %s; run %s without a name for Ansible, or check the spelling", name, filepath.Join(repo, "modules"), cmd.Name())
	}
	env, err := composeEnv(cmd)
	env.Root = m.Dir
	return m, env, err
}

// startModule starts m, after the modules it requires, if the machine can run
// it.
func startModule(cmd *cobra.Command, m module.Module, env compose.Env) error {
	if err := canRun(m); err != nil {
		return err
	}
	for _, name := range m.Requires {
		required, requiredEnv, err := loadModule(cmd, name)
		if err != nil {
			return fmt.Errorf("%s requires %s: %w", m.Name, name, err)
		}
		requiredEnv.Out, requiredEnv.Err = env.Out, env.Err
		if err := startModule(cmd, required, requiredEnv); err != nil {
			return fmt.Errorf("%s requires %s: %w", m.Name, name, err)
		}
	}
	return m.Up(env, module.Real())
}

// canRun checks the machine against the manifest.
func canRun(m module.Module) error {
	if err := doctor.Meets(host(), m.Tier); err != nil {
		return err
	}
	if m.KVM {
		if err := host().KVM(); err != nil {
			return fmt.Errorf("%s needs KVM: %w; turn on virtualisation in the firmware and give your user access to /dev/kvm", m.Name, err)
		}
	}
	return nil
}
