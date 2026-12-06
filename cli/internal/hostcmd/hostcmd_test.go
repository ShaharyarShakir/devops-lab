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

func TestAdd(t *testing.T) {
	env, out, _ := newEnv(t, "")
	if err := Add(env, "web-2", ""); err != nil {
		t.Fatal(err)
	}
	if want := "Added host web-2 (port 2230, user learner, groups [linux])\nInventories regenerated.\n"; out.String() != want {
		t.Errorf("output:\n%s", out)
	}
	data, _ := os.ReadFile(filepath.Join(env.Root, "inventory/local/hosts.yml"))
	if !strings.Contains(string(data), "web-2: {ansible_host: 127.0.0.1, ansible_port: 2230}") {
		t.Errorf("inventory not regenerated:\n%s", data)
	}
	// The next host takes the next free port.
	if err := Add(env, "web-3", ""); err != nil {
		t.Fatal(err)
	}
	hosts, _ := labhosts.Load(env.Root)
	if last := hosts[len(hosts)-1]; last.Name != "web-3" || last.Port != 2231 {
		t.Errorf("got %+v", last)
	}
}

func TestAddWithPort(t *testing.T) {
	env, _, _ := newEnv(t, "")
	if err := Add(env, "db-2", "2240"); err != nil {
		t.Fatal(err)
	}
	hosts, _ := labhosts.Load(env.Root)
	if hosts[2].Name != "db-2" || hosts[2].Port != 2240 {
		t.Errorf("got %+v", hosts)
	}
}

func TestAddErrors(t *testing.T) {
	for _, c := range []struct{ name, port, want string }{
		{"atlas", "", "atlas already exists"},
		{"Bad_Name", "", "invalid host name"},
		{"new", "2226", "already used by host atlas"},
		{"new", "2225", "already used by a lab service"},
		{"new", "0", "invalid port"},
		{"new", "70000", "invalid port"},
		{"new", "abc", "invalid port"},
	} {
		env, _, _ := newEnv(t, "")
		if err := Add(env, c.name, c.port); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %s: got %v, want %q", c.name, c.port, err, c.want)
		}
		if _, err := os.Stat(filepath.Join(env.Root, "compose.yml")); err == nil {
			t.Errorf("%s %s: files regenerated after an error", c.name, c.port)
		}
	}
}

func TestPickPortSkipsReserved(t *testing.T) {
	used := map[int]string{}
	for p := 2230; p <= 2299; p++ {
		used[p] = "x"
	}
	used[2226] = "x"
	if p, err := pickPort("", used); err != nil || p != 2227 {
		t.Errorf("got %d, %v", p, err)
	}
}

// Output recorded from the Bash version, which ./lab up, studio and shell parse.
func TestList(t *testing.T) {
	env, out, _ := newEnv(t, "")
	if err := List(env); err != nil {
		t.Fatal(err)
	}
	want := "Lab hosts:\n" +
		"  atlas\tport=2226\tuser=learner\tgroups=[linux]\n" +
		"  beacon\tport=2227\tuser=learner\tgroups=[linux,web]\n" +
		"  ledger\tport=2228\tuser=learner\tgroups=[linux,database]\n" +
		"  vaultbox\tport=2229\tuser=learner\tgroups=[linux,secrets]\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
	// The missing configuration was created from the default.
	if _, err := os.Stat(filepath.Join(env.Root, labhosts.ConfigPath)); err != nil {
		t.Error(err)
	}
}

func TestListBadConfig(t *testing.T) {
	env, out, _ := newEnv(t, "")
	labtest.WriteConfig(t, env.Root, "hosts:\n  a:\n    groups: [web]\n")
	if err := List(env); err == nil || !strings.Contains(err.Error(), "a has no port") {
		t.Fatalf("got %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("printed before failing:\n%s", out)
	}
}
