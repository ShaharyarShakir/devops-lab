package module

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
)

// newService is a module whose service.sh runs the given shell code.
func newService(t *testing.T, run string) (Module, compose.Env, Machine, *bytes.Buffer) {
	t.Helper()
	repo := t.TempDir()
	write(t, repo, "vm", "apiVersion: lab/v1alpha1\nname: vm\ntier: lite\nservice: service.sh\ndata: vm-data\nhealth: [http://x]\n")
	script := "#!/bin/sh\n[ \"$1\" = build ] && { echo built; echo b >>builds; exit; }\n" + run + "\n"
	if err := os.WriteFile(filepath.Join(repo, "modules/vm/service.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	m, found, err := Load(repo, "vm")
	if err != nil || !found {
		t.Fatalf("found %v, %v", found, err)
	}
	out := &bytes.Buffer{}
	machine := Machine{
		Wait: func(time.Duration) { time.Sleep(20 * time.Millisecond) },
		Healthy: func(string) error {
			if _, err := os.Stat(filepath.Join(repo, "ready")); err != nil {
				return errors.New("refused")
			}
			return nil
		},
	}
	env := compose.Env{Root: m.Dir, In: strings.NewReader("yes\n"), Out: out, Err: out}
	t.Cleanup(func() { _ = m.stopService(env) })
	return m, env, machine, out
}

const serve = `trap 'rm ready; exit 0' TERM
touch ready
while :; do sleep 0.02; done`

func TestServiceLifecycle(t *testing.T) {
	m, env, machine, out := newService(t, serve)
	data := filepath.Join(m.repo(), ".lab", "vm-data")
	if err := os.MkdirAll(data, 0o755); err != nil {
		t.Fatal(err)
	}
	for range 2 { // up is idempotent
		if err := m.Up(env, machine); err != nil {
			t.Fatal(err)
		}
	}
	if builds, _ := os.ReadFile(filepath.Join(m.repo(), "builds")); string(builds) != "b\n" {
		t.Errorf("built %q, want once", builds)
	}
	if err := m.Status(env, machine); err != nil || !strings.Contains(out.String(), "vm: running, process") {
		t.Errorf("status: %v, %s", err, out)
	}
	for range 2 {
		if err := m.Down(env); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(m.repo(), "ready")); err == nil {
		t.Error("the service did not get SIGTERM")
	}
	if _, err := os.Stat(data); err != nil {
		t.Errorf("down must keep the data: %v", err)
	}
	if err := m.Up(env, machine); err != nil {
		t.Fatal(err)
	}
	if err := m.Reset(env); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.running(); ok {
		t.Error("reset left it running")
	}
	if _, err := os.Stat(data); err == nil {
		t.Error("reset kept the data")
	}
}

func TestServiceThatStopsShowsItsLog(t *testing.T) {
	m, env, machine, _ := newService(t, "echo no kernel; exit 1")
	if err := m.Up(env, machine); err == nil || !strings.Contains(err.Error(), "no kernel") {
		t.Errorf("error %v, want the log", err)
	}
}

func TestServiceRefusesATakenAddress(t *testing.T) {
	m, env, machine, _ := newService(t, serve)
	machine.Healthy = func(string) error { return nil }
	if err := m.Up(env, machine); err == nil || !strings.Contains(err.Error(), "something else") {
		t.Errorf("error %v", err)
	}
}

func TestStalePIDFile(t *testing.T) {
	m, env, _, out := newService(t, serve)
	if err := os.MkdirAll(filepath.Dir(m.pidFile()), 0o755); err != nil {
		t.Fatal(err)
	}
	// This test's own PID, with another start time: a reused number.
	if err := os.WriteFile(m.pidFile(), []byte(fmt.Sprintf("%d 1\n", os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.Down(env); err != nil || !strings.Contains(out.String(), "not running") {
		t.Errorf("%v, %s", err, out)
	}
}

func TestLoadRejectsUnsafeFields(t *testing.T) {
	for _, line := range []string{"service: ../x.sh", "service: s.sh\ndata: ../x", "service: s.sh\ndata: ..", "data: x", "requires: [web]"} {
		repo := t.TempDir()
		write(t, repo, "web", "apiVersion: lab/v1alpha1\nname: web\ntier: lite\n"+line+"\n")
		if _, _, err := Load(repo, "web"); err == nil {
			t.Errorf("%q was accepted", line)
		}
	}
}
