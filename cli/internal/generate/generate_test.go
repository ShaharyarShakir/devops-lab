package generate

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/labtest"
	"go.yaml.in/yaml/v3"
)

var module = labtest.ModuleDir()

func copyModule(t *testing.T, config string) string { return labtest.Module(t, config) }

func parse(t *testing.T, path string) any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return v
}

func outputs() map[string]string {
	m := map[string]string{composeOutput: "compose.yml"}
	for _, inv := range Inventories {
		name := strings.Split(inv.Output, "/")[1]
		m[inv.Output] = "inventory-" + name + ".yml"
	}
	return m
}

// testdata/<case>/ holds a host configuration and what the Bash
// lab_hosts.sh generated from it. Go must produce the same YAML data.
func TestMatchesBashOutput(t *testing.T) {
	for _, c := range []string{"default", "extra"} {
		t.Run(c, func(t *testing.T) {
			root := copyModule(t, filepath.Join("testdata", c, "config.yml"))
			if err := All(root); err != nil {
				t.Fatal(err)
			}
			for out, want := range outputs() {
				got := parse(t, filepath.Join(root, out))
				if exp := parse(t, filepath.Join("testdata", c, want)); !reflect.DeepEqual(got, exp) {
					t.Errorf("%s differs from Bash output:\ngot  %v\nwant %v", out, got, exp)
				}
			}
		})
	}
}

func TestMissingConfigUsesDefault(t *testing.T) {
	root := copyModule(t, "")
	if err := All(root); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(root, ".lab/config/hosts.yml"))
	want, _ := os.ReadFile(filepath.Join(module, "templates/hosts.yml"))
	if !bytes.Equal(got, want) {
		t.Errorf("config not copied from the default")
	}
	if !reflect.DeepEqual(parse(t, filepath.Join(root, "compose.yml")), parse(t, "testdata/default/compose.yml")) {
		t.Errorf("compose.yml differs from the default")
	}
}

func TestOutputIsReadable(t *testing.T) {
	root := copyModule(t, "")
	if err := All(root); err != nil {
		t.Fatal(err)
	}
	for out := range outputs() {
		info, err := os.Stat(filepath.Join(root, out))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o644 {
			t.Errorf("%s: mode %v, want 0644", out, info.Mode().Perm())
		}
	}
}

// The generated files in the repository must match their templates.
func TestCommittedOutputIsCurrent(t *testing.T) {
	root := copyModule(t, filepath.Join(module, ".lab/config/hosts.yml"))
	if err := All(root); err != nil {
		t.Fatal(err)
	}
	for out := range outputs() {
		got, _ := os.ReadFile(filepath.Join(root, out))
		want, _ := os.ReadFile(filepath.Join(module, out))
		if !bytes.Equal(got, want) {
			t.Errorf("modules/ansible/%s is out of date; run ./lab regenerate-inventory", out)
		}
	}
}

func TestBadConfigWritesNothing(t *testing.T) {
	root := copyModule(t, "")
	labtest.WriteConfig(t, root, "hosts:\n  atlas:\n    user: learner\n")
	err := All(root)
	if err == nil || !strings.Contains(err.Error(), "atlas has no port") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "compose.yml")); err == nil {
		t.Error("compose.yml written despite the error")
	}
}

func TestHostNamedLikeAService(t *testing.T) {
	root := copyModule(t, "")
	labtest.WriteConfig(t, root, "hosts:\n  forge:\n    port: 2230\n")
	if err := All(root); err == nil || !strings.Contains(err.Error(), "rename the host") {
		t.Fatalf("got %v", err)
	}
}

func TestNotAModule(t *testing.T) {
	err := All(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "./lab") {
		t.Fatalf("got %v", err)
	}
}

// Compose must accept the generated file, when podman-compose is installed.
func TestComposeAcceptsOutput(t *testing.T) {
	pc, err := exec.LookPath("podman-compose")
	if err != nil {
		t.Skip("podman-compose not installed")
	}
	root := copyModule(t, "testdata/extra/config.yml")
	if err := All(root); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(pc, "-f", "compose.yml", "config")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SEMAPHORE_ADMIN_PASSWORD=x", "SEMAPHORE_ACCESS_KEY_ENCRYPTION=x", "STUDIO_PASSWORD=x")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("podman-compose config failed: %v\n%s", err, out)
	}
}

func TestReservedPorts(t *testing.T) {
	got, err := ReservedPorts(copyModule(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{2225, 3000, 8443}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
