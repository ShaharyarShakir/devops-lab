package module

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
)

func write(t *testing.T, repo, name, manifest string) {
	t.Helper()
	dir := filepath.Join(repo, "modules", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, Manifest), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, "web", "apiVersion: lab/v1alpha1\nname: web\ntier: lite\n")
	write(t, repo, "bad", "apiVersion: lab/v1alpha1\nname: other\ntier: lite\n")

	if m, found, err := Load(repo, "web"); err != nil || !found || m.Tier != "lite" {
		t.Errorf("web: %+v %v %v", m, found, err)
	}
	for _, name := range []string{"", "none", "../web"} {
		if _, found, err := Load(repo, name); err != nil || found {
			t.Errorf("%q: found %v, %v", name, found, err)
		}
	}
	if _, _, err := Load(repo, "bad"); err == nil {
		t.Error("a name that differs from the folder must fail")
	}
}

// The committed manifests must load.
func TestCommittedManifests(t *testing.T) {
	for _, name := range []string{"aws", "compute", "containers"} {
		if _, found, err := Load(filepath.Join("..", "..", ".."), name); err != nil || !found {
			t.Errorf("%s: found %v, %v", name, found, err)
		}
	}
}

func TestResetNeedsYes(t *testing.T) {
	var out bytes.Buffer
	env := compose.Env{In: strings.NewReader("y\n"), Out: &out, LookPath: func(string) (string, error) {
		t.Fatal("nothing may run without yes")
		return "", nil
	}}
	if err := (Module{Name: "web"}).Reset(env); err == nil {
		t.Error("expected an error")
	}
}

func TestUpFailsWhenNeverHealthy(t *testing.T) {
	var out bytes.Buffer
	env := compose.Env{Root: t.TempDir(), Out: &out, Err: &out, LookPath: func(string) (string, error) { return "true", nil }}
	tries := 0
	machine := Machine{
		Wait:    func(time.Duration) {},
		Healthy: func(string) error { tries++; return errors.New("refused") },
	}
	err := Module{Name: "web", Health: []string{"http://x"}}.Up(env, machine)
	if err == nil || tries != attempts || !strings.Contains(err.Error(), "./lab status web") {
		t.Errorf("tries %d, error %v", tries, err)
	}
}
