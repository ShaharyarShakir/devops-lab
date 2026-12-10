// Package module runs a lab module described by modules/<name>/module.yaml.
// The contract is in docs/specs/module-contract.md.
package module

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"go.yaml.in/yaml/v3"
)

// APIVersion is the version of module.yaml.
const APIVersion = "lab/v1alpha1"

// Manifest is the file that makes a folder a module.
const Manifest = "module.yaml"

// Module is one module.yaml.
type Module struct {
	Dir string `yaml:"-"`

	APIVersion  string            `yaml:"apiVersion"`
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Tier        string            `yaml:"tier"`
	Health      []string          `yaml:"health"` // URLs that answer 2xx when ready
	Versions    map[string]string `yaml:"versions"`
}

// Load returns the module called name; found is false if it has no manifest.
func Load(repo, name string) (m Module, found bool, err error) {
	if name == "" || name != filepath.Base(name) {
		return m, false, nil
	}
	dir := filepath.Join(repo, "modules", name)
	path := filepath.Join(dir, Manifest)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, false, nil
	}
	if err != nil {
		return m, false, fmt.Errorf("cannot read %s: %w; check its permissions", path, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return m, false, fmt.Errorf("invalid %s: %w; see docs/specs/module-contract.md", path, err)
	}
	if m.APIVersion != APIVersion || m.Name != name || m.Tier == "" {
		return m, false, fmt.Errorf("invalid %s: it needs apiVersion %s, name %s and a tier", path, APIVersion, name)
	}
	m.Dir = dir
	return m, true, nil
}

// Machine is what running a module uses besides compose.Env.
type Machine struct {
	// Healthy returns nil once url answers 2xx.
	Healthy func(url string) error
	// Wait pauses between health checks.
	Wait func(time.Duration)
}

// attempts times pause is how long Up waits for a service.
const (
	attempts = 60
	pause    = time.Second
)

// Real checks health over HTTP.
func Real() Machine {
	client := &http.Client{Timeout: 5 * time.Second}
	return Machine{
		Wait: time.Sleep,
		Healthy: func(url string) error {
			res, err := client.Get(url)
			if err != nil {
				return err
			}
			res.Body.Close()
			if res.StatusCode/100 != 2 {
				return fmt.Errorf("it answered %s", res.Status)
			}
			return nil
		},
	}
}

func run(env compose.Env, args ...string) error {
	cmd, err := compose.Command(env, args...)
	if err != nil {
		return err
	}
	if err := cmd.Run(); err != nil {
		// Not wrapped: main prints nothing for an *exec.ExitError.
		return fmt.Errorf("podman-compose %s failed: %v; see the output above", strings.Join(args, " "), err)
	}
	return nil
}

// Up starts the module and returns once it is healthy. env.Root is m.Dir.
func (m Module) Up(env compose.Env, machine Machine) error {
	if err := run(env, "up", "-d"); err != nil {
		return err
	}
	for _, url := range m.Health {
		var err error
		for i := 0; i < attempts; i++ {
			if err = machine.Healthy(url); err == nil {
				break
			}
			machine.Wait(pause)
		}
		if err != nil {
			return fmt.Errorf("%s is not ready at %s: %v; check ./lab status %s and free the port if something else uses it", m.Name, url, err, m.Name)
		}
		fmt.Fprintf(env.Out, "Ready: %s\n", url)
	}
	return nil
}

// Down removes the module's containers and keeps its data.
func (m Module) Down(env compose.Env) error { return run(env, "down") }

// Status shows the containers and the health of each service.
func (m Module) Status(env compose.Env, machine Machine) error {
	if err := run(env, "ps"); err != nil {
		return err
	}
	for _, url := range m.Health {
		state := "healthy"
		if machine.Healthy(url) != nil {
			state = "not answering"
		}
		fmt.Fprintf(env.Out, "%s: %s\n", url, state)
	}
	return nil
}

// Reset removes containers and data, after the user types yes.
func (m Module) Reset(env compose.Env) error {
	fmt.Fprintf(env.Out, "This deletes the containers and data of %s. Type yes to continue: ", m.Name)
	answer, _ := bufio.NewReader(env.In).ReadString('\n') // EOF means no
	if strings.TrimSpace(answer) != "yes" {
		return errors.New("nothing was deleted; run it again and type yes")
	}
	return run(env, "down", "-v")
}
