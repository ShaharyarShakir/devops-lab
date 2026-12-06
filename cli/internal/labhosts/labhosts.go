// Package labhosts reads the lab's host configuration, .lab/config/hosts.yml.
package labhosts

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Paths relative to a module's root.
const (
	ConfigPath  = ".lab/config/hosts.yml"
	DefaultPath = "templates/hosts.yml"
)

// DefaultGroup holds every host.
const DefaultGroup = "linux"

// Host is one managed host.
type Host struct {
	Name   string
	Port   int
	Groups []string // Always starts with DefaultGroup; no duplicates.
}

type file struct {
	Hosts map[string]struct {
		Port   *int     `yaml:"port"`
		Groups []string `yaml:"groups"`
	} `yaml:"hosts"`
}

var validName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// ValidName reports whether name can be a host name.
func ValidName(name string) bool {
	return len(name) <= 63 && validName.MatchString(name)
}

// EnsureConfig copies the default configuration into place if none exists.
func EnsureConfig(root string) error {
	path := filepath.Join(root, ConfigPath)
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	data, err := os.ReadFile(filepath.Join(root, DefaultPath))
	if err != nil {
		return fmt.Errorf("%s is missing and the default %s cannot be read: %w; restore it with git checkout", ConfigPath, DefaultPath, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Load reads and checks the configuration under root. Hosts are sorted by name.
func Load(root string) ([]Host, error) {
	data, err := os.ReadFile(filepath.Join(root, ConfigPath))
	if err != nil {
		return nil, err
	}
	hosts, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ConfigPath, err)
	}
	return hosts, nil
}

// Parse checks a configuration file's content. Hosts are sorted by name.
func Parse(data []byte) ([]Host, error) {
	const fix = "fix the file, or restore it with git checkout"
	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%w; %s", err, fix)
	}

	hosts := make([]Host, 0, len(f.Hosts))
	usedBy := map[int]string{}
	for name, h := range f.Hosts {
		if !ValidName(name) {
			return nil, fmt.Errorf("invalid host name %q: use up to 63 lowercase letters, digits and inner hyphens; %s", name, fix)
		}
		if h.Port == nil {
			return nil, fmt.Errorf("host %s has no port; add one, for example port: 2230", name)
		}
		port := *h.Port
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("host %s: invalid port %d; use 1-65535", name, port)
		}
		if other, ok := usedBy[port]; ok {
			a, b := min(name, other), max(name, other)
			return nil, fmt.Errorf("hosts %s and %s both use port %d; give each host its own port", a, b, port)
		}
		usedBy[port] = name

		groups := []string{DefaultGroup}
		for _, g := range h.Groups {
			if g == "" {
				return nil, fmt.Errorf("host %s has an empty group name; remove it", name)
			}
			if !slices.Contains(groups, g) {
				groups = append(groups, g)
			}
		}
		hosts = append(hosts, Host{Name: name, Port: port, Groups: groups})
	}
	slices.SortFunc(hosts, func(a, b Host) int { return strings.Compare(a.Name, b.Name) })
	return hosts, nil
}
