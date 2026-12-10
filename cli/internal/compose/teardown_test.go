package compose

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakePodman is a machine whose podman logs each call to the returned file.
// "ps" lists "mine" only for the filter of env.Root, which is a symlink to the
// real folder; body can override any call.
func fakePodman(t *testing.T, body string) (Env, string) {
	t.Helper()
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	root := filepath.Join(dir, "link")
	if err := os.MkdirAll(filepath.Join(real, filepath.Dir(SSHKey)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{SSHKey, SSHKey + ".pub", ".lab/ssh/control_ed25519"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("key"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "log")
	script := filepath.Join(dir, "podman")
	content := "#!/bin/sh\necho \"$*\" >>'" + log + "'\n" + body + "\n" +
		"[ \"$*\" = 'ps -aq --filter label=com.docker.compose.project.working_dir=" + resolved + "' ] && printf 'a1\\nb2\\n'\nexit 0\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return Env{Root: root, Out: &bytes.Buffer{}, Err: &bytes.Buffer{},
		LookPath: func(string) (string, error) { return script, nil }}, log
}

func calls(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func exists(env Env, name string) bool {
	_, err := os.Stat(filepath.Join(env.Root, name))
	return err == nil
}

func TestDown(t *testing.T) {
	env, log := fakePodman(t, "")
	if err := Down(env); err != nil {
		t.Fatal(err)
	}
	got := calls(t, log)
	want := []string{"rm -f a1 b2", "network exists ansible-lab", "network rm ansible-lab"}
	if len(got) != 4 || strings.Join(got[1:], ";") != strings.Join(want, ";") {
		t.Errorf("calls: %q", got)
	}
	if !exists(env, SSHKey) || !exists(env, SSHKey+".pub") {
		t.Error("down deleted the SSH key")
	}
}

func TestReset(t *testing.T) {
	env, _ := fakePodman(t, "")
	for range 2 { // the second run has no key left to delete
		if err := Reset(env); err != nil {
			t.Fatal(err)
		}
	}
	if exists(env, SSHKey) || exists(env, SSHKey+".pub") {
		t.Error("the SSH key is still there")
	}
	if !exists(env, ".lab/ssh/control_ed25519") {
		t.Error("another key was deleted")
	}
}

func TestNothingToRemove(t *testing.T) {
	env, log := fakePodman(t, `case "$1" in ps) exit 0;; network) exit 1;; esac`)
	if err := Down(env); err != nil {
		t.Fatal(err)
	}
	if got := calls(t, log); len(got) != 2 {
		t.Errorf("calls: %q", got)
	}
	if out := env.Out.(*bytes.Buffer).String(); !strings.Contains(out, "No lab containers to remove.") {
		t.Errorf("output: %s", out)
	}
}

func TestResetFailuresKeepTheKey(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"list":           {`[ "$1" = ps ] && exit 125`, "cannot list"},
		"remove":         {`[ "$1" = rm ] && exit 2`, "cannot remove the lab containers"},
		"network check":  {`[ "$1 $2" = "network exists" ] && exit 125`, "cannot check the network"},
		"network in use": {`[ "$1 $2" = "network rm" ] && exit 2`, "podman ps -a --filter network=ansible-lab"},
		"users unknown":  {`[ "$1 $2" = "network rm" ] && exit 2; [ "$1 $4" = "ps network=ansible-lab" ] && exit 125`, "cannot be removed"},
	} {
		env, _ := fakePodman(t, tc.body)
		err := Reset(env)
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "SSH key was kept") {
			t.Errorf("%s: got %v", name, err)
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) { // main would not print it
			t.Errorf("%s: message would be hidden", name)
		}
		if !exists(env, SSHKey) || !exists(env, SSHKey+".pub") {
			t.Errorf("%s: the SSH key was deleted", name)
		}
	}
}

func TestDownRequiresTools(t *testing.T) {
	env, _ := fakePodman(t, "")
	env.LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	if err := Reset(env); err == nil || !strings.Contains(err.Error(), "podman is required") {
		t.Errorf("got %v", err)
	}
	if !exists(env, SSHKey) {
		t.Error("the SSH key was deleted")
	}
}

// otherCheckout makes the network refuse removal while "ps" lists containers
// on it, as when another checkout's containers (even stopped) still use it.
const otherCheckout = `[ "$1 $2" = "network rm" ] && exit 2
[ "$1 $2 $3 $4" = "ps -aq --filter network=ansible-lab" ] && printf 'x9\ny8\n'`

func TestDownKeepsNetworkOfAnotherCheckout(t *testing.T) {
	env, log := fakePodman(t, otherCheckout)
	if err := Down(env); err != nil {
		t.Fatalf("a network used by another checkout is not an error: %v", err)
	}
	out := env.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "Kept the network ansible-lab: 2 container(s) of another checkout") ||
		strings.Contains(out, "and network removed") {
		t.Errorf("output: %s", out)
	}
	if got := calls(t, log); got[1] != "rm -f a1 b2" {
		t.Errorf("only this checkout's containers may be removed: %q", got)
	}
	if !exists(env, SSHKey) {
		t.Error("down deleted the SSH key")
	}
}

func TestResetKeepsNetworkOfAnotherCheckoutAndDeletesKey(t *testing.T) {
	env, _ := fakePodman(t, otherCheckout)
	if err := Reset(env); err != nil {
		t.Fatal(err)
	}
	if exists(env, SSHKey) || exists(env, SSHKey+".pub") {
		t.Error("reset kept the SSH key")
	}
}
