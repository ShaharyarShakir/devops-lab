package hostcmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/labhosts"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labtest"
)

func newEnv(t *testing.T, input string, running ...string) (Env, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errOut bytes.Buffer
	return Env{
		Root:    labtest.Module(t, ""),
		In:      strings.NewReader(input),
		Out:     &out,
		Err:     &errOut,
		Running: func(string, string) []string { return running },
	}, &out, &errOut
}

func hostNames(t *testing.T, root string) string {
	t.Helper()
	hosts, err := labhosts.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, h := range hosts {
		names = append(names, h.Name)
	}
	return strings.Join(names, " ")
}

func TestRemoveConfirmed(t *testing.T) {
	env, out, errOut := newEnv(t, "yes\n")
	if err := Remove(env, "vaultbox"); err != nil {
		t.Fatal(err)
	}
	if got := hostNames(t, env.Root); got != "atlas beacon ledger" {
		t.Errorf("hosts: %s", got)
	}
	if !strings.HasSuffix(out.String(), "Removed host vaultbox\nInventories regenerated.\n") {
		t.Errorf("output:\n%s", out)
	}
	if !strings.Contains(errOut.String(), "one of the original lab hosts") {
		t.Errorf("no warning for an original host:\n%s", errOut)
	}
	// The removed host's group must be gone from every generated file.
	for _, f := range []string{"inventory/lab/hosts.yml", "inventory/local/hosts.yml", "compose.yml"} {
		data, _ := os.ReadFile(filepath.Join(env.Root, f))
		if bytes.Contains(data, []byte("vaultbox")) || bytes.Contains(data, []byte("secrets")) {
			t.Errorf("%s still mentions vaultbox or its group:\n%s", f, data)
		}
	}
}

func TestRemoveCancelled(t *testing.T) {
	for _, input := range []string{"no\n", "YES\n", ""} {
		env, out, _ := newEnv(t, input)
		if err := Remove(env, "atlas"); err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(out.String(), "Removal cancelled.\n") {
			t.Errorf("%q: output:\n%s", input, out)
		}
		if got := hostNames(t, env.Root); got != "atlas beacon ledger vaultbox" {
			t.Errorf("%q: hosts changed: %s", input, got)
		}
		if _, err := os.Stat(filepath.Join(env.Root, "compose.yml")); err == nil {
			t.Errorf("%q: files regenerated after cancel", input)
		}
	}
}

func TestRemoveUnknownHost(t *testing.T) {
	env, out, _ := newEnv(t, "yes\n")
	err := Remove(env, "nope")
	if err == nil || !strings.Contains(err.Error(), "./lab hosts") {
		t.Fatalf("got %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("printed before failing:\n%s", out)
	}
}

func TestRemoveWarnsAboutRunningContainer(t *testing.T) {
	env, _, errOut := newEnv(t, "no\n", "ansible_beacon_1")
	if err := Remove(env, "beacon"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut.String(), "podman rm -f ansible_beacon_1") {
		t.Errorf("no running warning:\n%s", errOut)
	}
}

func TestRemoveAddedHostHasNoOriginalWarning(t *testing.T) {
	env, _, errOut := newEnv(t, "yes\n")
	labtest.WriteConfig(t, env.Root, "hosts:\n  extra:\n    port: 2230\n    groups: [web]\n")
	if err := Remove(env, "extra"); err != nil {
		t.Fatal(err)
	}
	if errOut.Len() != 0 {
		t.Errorf("unexpected warning:\n%s", errOut)
	}
}
