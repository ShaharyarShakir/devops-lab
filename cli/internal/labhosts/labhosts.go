// Package labhosts reads the lab's host configuration, .lab/config/hosts.yml.
package labhosts

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/atomicfile"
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

// RemoveHost deletes a host and everything under it from the configuration.
func RemoveHost(root, name string) error {
	return edit(root, func(hosts *yaml.Node) error {
		for i := 0; i+1 < len(hosts.Content); i += 2 {
			if hosts.Content[i].Value == name {
				hosts.Content = slices.Delete(hosts.Content, i, i+2)
				return nil
			}
		}
		return fmt.Errorf("host %s does not exist; run ./lab hosts to list them", name)
	})
}

// edit changes the hosts mapping and writes the file back, keeping comments.
// It never writes a configuration that Parse rejects.
func edit(root string, change func(hosts *yaml.Node) error) error {
	path := filepath.Join(root, ConfigPath)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("%s: %w; fix the file, or restore it with git checkout", ConfigPath, err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("%s must be a mapping with a hosts: key; fix the file, or restore it with git checkout", ConfigPath)
	}
	top := doc.Content[0]
	var hosts *yaml.Node
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "hosts" {
			hosts = top.Content[i+1]
		}
	}
	if hosts == nil {
		hosts = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		top.Content = append(top.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "hosts"}, hosts)
	}
	if hosts.Kind == yaml.ScalarNode && hosts.Tag == "!!null" {
		*hosts = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	}
	if hosts.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: hosts must be a mapping; fix the file, or restore it with git checkout", ConfigPath)
	}
	// Write block style, even if the file started as {} or hosts: {}.
	top.Style, hosts.Style = 0, 0
	if err := change(hosts); err != nil {
		return err
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	if _, err := Parse(buf.Bytes()); err != nil {
		return fmt.Errorf("%s: %w", ConfigPath, err)
	}
	return atomicfile.Write(path, buf.Bytes(), 0o644)
}

// AddHost appends a host in the default group.
func AddHost(root, name string, port int) error {
	if !ValidName(name) {
		return fmt.Errorf("invalid host name %q: use up to 63 lowercase letters, digits and inner hyphens", name)
	}
	return edit(root, func(hosts *yaml.Node) error {
		for i := 0; i+1 < len(hosts.Content); i += 2 {
			if hosts.Content[i].Value == name {
				return fmt.Errorf("host %s already exists; pick another name or run ./lab remove-host %s first", name, name)
			}
		}
		var host yaml.Node
		if err := host.Encode(struct {
			Port   int      `yaml:"port"`
			User   string   `yaml:"user"`
			Groups []string `yaml:"groups"`
		}{port, "learner", []string{DefaultGroup}}); err != nil {
			return err
		}
		hosts.Content = append(hosts.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}, &host)
		return nil
	})
}
