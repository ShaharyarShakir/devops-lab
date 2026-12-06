// Package hostcmd implements the host management commands of a lab module.
package hostcmd

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/generate"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labhosts"
)

// Env is what the host commands use from the machine.
type Env struct {
	Root string // the module folder
	In   io.Reader
	Out  io.Writer
	Err  io.Writer
	// Running returns the names of running containers for a host, or nil.
	Running func(root, host string) []string
}

// originals are the hosts the lab ships with.
var originals = []string{"atlas", "beacon", "ledger", "vaultbox"}

// Remove asks for confirmation, then removes a host and regenerates the
// generated files. Not typing "yes" cancels without an error.
func Remove(env Env, name string) error {
	if err := labhosts.EnsureConfig(env.Root); err != nil {
		return err
	}
	hosts, err := labhosts.Load(env.Root)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(hosts, func(h labhosts.Host) bool { return h.Name == name }) {
		return fmt.Errorf("host %s does not exist; run ./lab hosts to list them", name)
	}

	if slices.Contains(originals, name) {
		fmt.Fprintf(env.Err, "Warning: %s is one of the original lab hosts (%s).\n", name, strings.Join(originals, "/"))
		fmt.Fprintln(env.Err, "Removing it will break existing working commands and expected behavior.")
	}
	fmt.Fprintf(env.Out, "You are about to remove host: %s\n", name)
	fmt.Fprintln(env.Out, "Effects:")
	fmt.Fprintf(env.Out, "  - Remove %s from host configuration (source of truth)\n", name)
	fmt.Fprintln(env.Out, "  - Regenerate lab/local/Semaphore inventories and compose.yml")
	fmt.Fprintln(env.Out, "  - No containers, persistent volumes or SSH keys will be removed by this command")
	fmt.Fprintln(env.Out)
	if names := env.Running(env.Root, name); len(names) > 0 {
		fmt.Fprintf(env.Err, "Host container appears to be running: %s\n", strings.Join(names, ", "))
		fmt.Fprintf(env.Err, "It keeps running after removal; remove it with: podman rm -f %s\n", strings.Join(names, " "))
	}

	fmt.Fprint(env.Out, `Type "yes" to confirm removal: `)
	answer, _ := bufio.NewReader(env.In).ReadString('\n')
	if strings.TrimRight(answer, "\r\n") != "yes" {
		fmt.Fprintln(env.Out, "Removal cancelled.")
		return nil
	}

	if err := labhosts.RemoveHost(env.Root, name); err != nil {
		return err
	}
	if err := generate.All(env.Root); err != nil {
		return err
	}
	fmt.Fprintf(env.Out, "Removed host %s\n", name)
	fmt.Fprintln(env.Out, "Inventories regenerated.")
	return nil
}

// Add adds a host in the linux group and regenerates the generated files.
// An empty port picks the first free one, from 2230-2299 first.
func Add(env Env, name, port string) error {
	if err := labhosts.EnsureConfig(env.Root); err != nil {
		return err
	}
	hosts, err := labhosts.Load(env.Root)
	if err != nil {
		return err
	}
	if !labhosts.ValidName(name) {
		return fmt.Errorf("invalid host name %q: use up to 63 lowercase letters, digits and inner hyphens", name)
	}
	if slices.ContainsFunc(hosts, func(h labhosts.Host) bool { return h.Name == name }) {
		return fmt.Errorf("host %s already exists; pick another name or run ./lab remove-host %s first", name, name)
	}
	reserved, err := generate.ReservedPorts(env.Root)
	if err != nil {
		return err
	}
	used := map[int]string{}
	for _, p := range reserved {
		used[p] = "a lab service"
	}
	for _, h := range hosts {
		used[h.Port] = "host " + h.Name
	}
	p, err := pickPort(port, used)
	if err != nil {
		return err
	}

	if err := labhosts.AddHost(env.Root, name, p); err != nil {
		return err
	}
	if err := generate.All(env.Root); err != nil {
		return err
	}
	fmt.Fprintf(env.Out, "Added host %s (port %d, user learner, groups [%s])\n", name, p, labhosts.DefaultGroup)
	fmt.Fprintln(env.Out, "Inventories regenerated.")
	return nil
}

func pickPort(preferred string, used map[int]string) (int, error) {
	if preferred != "" {
		p, err := strconv.Atoi(preferred)
		if err != nil || p < 1 || p > 65535 {
			return 0, fmt.Errorf("invalid port %q; use a number from 1 to 65535", preferred)
		}
		if owner, ok := used[p]; ok {
			return 0, fmt.Errorf("port %d is already used by %s; pick another, or leave out --port", p, owner)
		}
		return p, nil
	}
	for _, r := range [][2]int{{2230, 2299}, {2226, 9999}} {
		for p := r[0]; p <= r[1]; p++ {
			if _, ok := used[p]; !ok {
				return p, nil
			}
		}
	}
	return 0, fmt.Errorf("no free port between 2226 and 9999; remove a host or pass --port")
}

// List prints every host, one per line, in the format the Bash ./lab parses:
// NAME<TAB>port=PORT<TAB>user=learner<TAB>groups=[a,b].
func List(env Env) error {
	if err := labhosts.EnsureConfig(env.Root); err != nil {
		return err
	}
	hosts, err := labhosts.Load(env.Root)
	if err != nil {
		return err
	}
	fmt.Fprintln(env.Out, "Lab hosts:")
	for _, h := range hosts {
		fmt.Fprintf(env.Out, "  %s\tport=%d\tuser=learner\tgroups=[%s]\n", h.Name, h.Port, strings.Join(h.Groups, ","))
	}
	return nil
}
