// Package generate writes a module's inventories and compose.yml from its
// host configuration and the templates in templates/ (see its README.md).
package generate

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/atomicfile"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labhosts"
	"go.yaml.in/yaml/v3"
)

const (
	header      = "# Generated from .lab/config/hosts.yml by ./lab regenerate-inventory.\n# Do not edit: change templates/ or the host configuration instead.\n"
	hostKey     = "x-lab-host"
	hostVarsKey = "x-lab-host-vars"
	hostVar     = "__HOST__"
	portVar     = "__PORT__"
)

// Inventories maps each inventory template to its output, relative to the module root.
var Inventories = []struct{ Template, Output string }{
	{"templates/inventory/lab.yml", "inventory/lab/hosts.yml"},
	{"templates/inventory/local.yml", "inventory/local/hosts.yml"},
	{"templates/inventory/semaphore.yml", "inventory/semaphore/hosts.yml"},
}

const (
	composeTemplate = "templates/compose.yml"
	composeOutput   = "compose.yml"
)

// All creates the default host configuration if it is missing, then writes
// every inventory and compose.yml under root.
func All(root string) error {
	if _, err := os.Stat(filepath.Join(root, composeTemplate)); err != nil {
		return fmt.Errorf("%s not found in %s; run this through ./lab from the repository", composeTemplate, root)
	}
	if err := labhosts.EnsureConfig(root); err != nil {
		return err
	}
	hosts, err := labhosts.Load(root)
	if err != nil {
		return err
	}

	outputs := map[string][]byte{}
	for _, inv := range Inventories {
		tmpl, err := readTemplate(root, inv.Template)
		if err != nil {
			return err
		}
		if outputs[inv.Output], err = Inventory(tmpl, hosts); err != nil {
			return fmt.Errorf("%s: %w", inv.Template, err)
		}
	}
	tmpl, err := readTemplate(root, composeTemplate)
	if err != nil {
		return err
	}
	if outputs[composeOutput], err = Compose(tmpl, hosts); err != nil {
		return fmt.Errorf("%s: %w", composeTemplate, err)
	}

	// Write only once everything has been generated.
	for _, inv := range Inventories {
		if err := writeFile(root, inv.Output, outputs[inv.Output]); err != nil {
			return err
		}
	}
	return writeFile(root, composeOutput, outputs[composeOutput])
}

// Inventory fills an Ansible inventory template: every host goes in its
// groups under all.children, with the template's host variables.
func Inventory(tmpl *yaml.Node, hosts []labhosts.Host) ([]byte, error) {
	doc := tmpl.Content[0]
	all := lookup(doc, "all")
	if all == nil || all.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("the template needs an all: mapping")
	}
	if lookup(all, "children") != nil {
		return nil, fmt.Errorf("remove all.children: it is generated from the host configuration")
	}
	hostVars := remove(doc, hostVarsKey)

	var groups []string
	for _, h := range hosts {
		for _, g := range h.Groups {
			if !slices.Contains(groups, g) {
				groups = append(groups, g)
			}
		}
	}
	slices.Sort(groups)

	children := mapping()
	for _, g := range groups {
		members := mapping()
		for _, h := range hosts {
			if !slices.Contains(h.Groups, g) {
				continue
			}
			value := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"}
			if hostVars != nil {
				value = fill(hostVars, h)
				value.Style = yaml.FlowStyle
			}
			add(members, h.Name, value)
		}
		group := mapping()
		add(group, "hosts", members)
		add(children, g, group)
	}
	add(all, "children", children)
	return encode(tmpl)
}

// Compose fills a Compose template: x-lab-host becomes one service per host,
// placed before the template's own services.
func Compose(tmpl *yaml.Node, hosts []labhosts.Host) ([]byte, error) {
	doc := tmpl.Content[0]
	service := remove(doc, hostKey)
	if service == nil {
		return nil, fmt.Errorf("add an %s: service for the managed hosts", hostKey)
	}
	services := lookup(doc, "services")
	if services == nil || services.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("the template needs a services: mapping")
	}

	generated := mapping()
	for _, h := range hosts {
		if lookup(services, h.Name) != nil {
			return nil, fmt.Errorf("host %s has the name of a lab service; rename the host in %s", h.Name, labhosts.ConfigPath)
		}
		add(generated, h.Name, fill(service, h))
	}
	services.Content = append(generated.Content, services.Content...)
	return encode(tmpl)
}

func readTemplate(root, path string) (*yaml.Node, error) {
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return nil, fmt.Errorf("cannot read template: %w; restore it with git checkout", err)
	}
	var n yaml.Node
	if err := yaml.Unmarshal(data, &n); err != nil {
		return nil, fmt.Errorf("%s: %w; fix the template", path, err)
	}
	if n.Kind != yaml.DocumentNode || len(n.Content) != 1 || n.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s must be a YAML mapping; fix the template", path)
	}
	return &n, nil
}

func encode(doc *yaml.Node) ([]byte, error) {
	stripComments(doc)
	var buf bytes.Buffer
	buf.WriteString(header)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeFile(root, path string, data []byte) error {
	return atomicfile.Write(filepath.Join(root, path), data, 0o644)
}

// fill returns a copy of n with the host's name and port filled in.
func fill(n *yaml.Node, h labhosts.Host) *yaml.Node {
	c := *n
	c.Content = nil
	for _, child := range n.Content {
		c.Content = append(c.Content, fill(child, h))
	}
	if c.Kind == yaml.ScalarNode {
		if c.Value == portVar {
			c.Tag, c.Style = "!!int", 0
		}
		c.Value = strings.ReplaceAll(c.Value, hostVar, h.Name)
		c.Value = strings.ReplaceAll(c.Value, portVar, strconv.Itoa(h.Port))
	}
	return &c
}

func mapping() *yaml.Node { return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"} }

func add(m *yaml.Node, key string, value *yaml.Node) {
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
}

func lookup(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// remove deletes key from m and returns its value.
func remove(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			v := m.Content[i+1]
			m.Content = slices.Delete(m.Content, i, i+2)
			return v
		}
	}
	return nil
}

func stripComments(n *yaml.Node) {
	n.HeadComment, n.LineComment, n.FootComment = "", "", ""
	for _, c := range n.Content {
		stripComments(c)
	}
}

// ReservedPorts returns the host ports that the template's own services
// publish, such as control's SSH port. Lab hosts must not use them.
func ReservedPorts(root string) ([]int, error) {
	tmpl, err := readTemplate(root, composeTemplate)
	if err != nil {
		return nil, err
	}
	services := lookup(tmpl.Content[0], "services")
	if services == nil {
		return nil, nil
	}
	var ports []int
	for i := 1; i < len(services.Content); i += 2 {
		published := lookup(services.Content[i], "ports")
		if published == nil {
			continue
		}
		for _, p := range published.Content {
			// [IP:]HOST:CONTAINER[/PROTOCOL]
			parts := strings.Split(p.Value, ":")
			if len(parts) < 2 {
				continue
			}
			if port, err := strconv.Atoi(parts[len(parts)-2]); err == nil {
				ports = append(ports, port)
			}
		}
	}
	return ports, nil
}
