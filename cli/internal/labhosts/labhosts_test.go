package labhosts

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	hosts, err := Parse([]byte(`
hosts:
  zeta:
    port: 2231
    user: learner
    groups: [web, linux, web]
  alpha:
    port: 2230
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Host{
		{Name: "alpha", Port: 2230, Groups: []string{"linux"}},
		{Name: "zeta", Port: 2231, Groups: []string{"linux", "web"}},
	}
	if !reflect.DeepEqual(hosts, want) {
		t.Errorf("got %+v", hosts)
	}
}

func TestParseErrors(t *testing.T) {
	for _, c := range []struct{ name, yaml, want string }{
		{"bad name", "hosts:\n  Atlas:\n    port: 2226\n", `invalid host name "Atlas"`},
		{"long name", "hosts:\n  " + strings.Repeat("a", 64) + ":\n    port: 2226\n", "invalid host name"},
		{"no port", "hosts:\n  atlas:\n    user: learner\n", "atlas has no port"},
		{"bad port", "hosts:\n  atlas:\n    port: 70000\n", "invalid port 70000"},
		{"port text", "hosts:\n  atlas:\n    port: abc\n", "fix the file"},
		{"same port", "hosts:\n  b:\n    port: 2226\n  a:\n    port: 2226\n", "hosts a and b both use port 2226"},
		{"empty group", "hosts:\n  atlas:\n    port: 2226\n    groups: ['']\n", "empty group"},
		// What the Bash remove-host leaves behind when it removes vaultbox.
		{"remove-host leftovers", "hosts:\n  ledger:\n    port: 2228\n    groups:\n      - linux\n    groups:\n      - secrets\n", "already defined"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse([]byte(c.yaml))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, ConfigPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func readConfig(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ConfigPath))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The default configuration, as in templates/hosts.yml.
const defaultConfig = `# Source of truth for lab hosts
hosts:
  atlas:
    port: 2226
    user: learner
    groups:
      - linux
  beacon:
    port: 2227
    user: learner
    groups:
      - linux
      - web
  ledger:
    port: 2228
    user: learner
    groups:
      - linux
      - database
  vaultbox:
    port: 2229
    user: learner
    groups:
      - linux
      - secrets
`

// The Bash remove-host left the removed host's groups behind, attached to
// the previous host. Removal must take the whole host away.
func TestRemoveHostRemovesGroups(t *testing.T) {
	root := writeConfig(t, defaultConfig)
	if err := RemoveHost(root, "vaultbox"); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(defaultConfig, "  vaultbox:\n    port: 2229\n    user: learner\n    groups:\n      - linux\n      - secrets\n", "", 1)
	if got := readConfig(t, root); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRemoveHostKeepsComments(t *testing.T) {
	root := writeConfig(t, "# top\nhosts:\n  # first\n  a:\n    port: 2230 # web\n  b:\n    port: 2231\n")
	if err := RemoveHost(root, "b"); err != nil {
		t.Fatal(err)
	}
	if got, want := readConfig(t, root), "# top\nhosts:\n  # first\n  a:\n    port: 2230 # web\n"; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRemoveHostErrors(t *testing.T) {
	root := writeConfig(t, defaultConfig)
	if err := RemoveHost(root, "nope"); err == nil || !strings.Contains(err.Error(), "nope does not exist") {
		t.Fatalf("got %v", err)
	}
	if got := readConfig(t, root); got != defaultConfig {
		t.Errorf("file changed after an error")
	}
	// Never write a file that the next command cannot read.
	bad := defaultConfig + "  broken:\n    groups: [web]\n"
	root = writeConfig(t, bad)
	if err := RemoveHost(root, "atlas"); err == nil || !strings.Contains(err.Error(), "broken has no port") {
		t.Fatalf("got %v", err)
	}
	if got := readConfig(t, root); got != bad {
		t.Errorf("file changed after an error")
	}
}

func TestRemoveLastHost(t *testing.T) {
	root := writeConfig(t, "hosts:\n  a:\n    port: 2230\n")
	if err := RemoveHost(root, "a"); err != nil {
		t.Fatal(err)
	}
	if hosts, err := Load(root); err != nil || len(hosts) != 0 {
		t.Errorf("got %v, %v", hosts, err)
	}
}

func TestAddHost(t *testing.T) {
	root := writeConfig(t, defaultConfig)
	if err := AddHost(root, "web-2", 2230); err != nil {
		t.Fatal(err)
	}
	want := defaultConfig + "  web-2:\n    port: 2230\n    user: learner\n    groups:\n      - linux\n"
	if got := readConfig(t, root); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestAddHostToEmptyConfig(t *testing.T) {
	for _, content := range []string{"hosts:\n", "# nothing yet\n{}\n"} {
		root := writeConfig(t, content)
		if err := AddHost(root, "a", 2230); err != nil {
			t.Fatalf("%q: %v", content, err)
		}
		if hosts, err := Load(root); err != nil || len(hosts) != 1 {
			t.Errorf("%q: got %v, %v", content, hosts, err)
		}
	}
}

func TestAddHostErrors(t *testing.T) {
	for _, c := range []struct {
		name string
		port int
		want string
	}{
		{"atlas", 2230, "atlas already exists"},
		{"Bad", 2230, "invalid host name"},
		{"new", 2226, "both use port 2226"},
	} {
		root := writeConfig(t, defaultConfig)
		if err := AddHost(root, c.name, c.port); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
		if readConfig(t, root) != defaultConfig {
			t.Errorf("%s: file changed after an error", c.name)
		}
	}
}
