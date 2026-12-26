package module

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/atomicfile"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
)

// A service module runs one program on the host, in the background, instead of
// containers. Its script is called with "build" to prepare, then with "run" to
// serve in the foreground until SIGTERM.

// stopWait is how long Down waits after SIGTERM before it kills the service.
const stopWait = 45 * time.Second

func (m Module) repo() string    { return filepath.Dir(filepath.Dir(m.Dir)) }
func (m Module) pidFile() string { return filepath.Join(m.repo(), ".lab", "run", m.Name+".pid") }
func (m Module) logFile() string { return filepath.Join(m.repo(), ".lab", "run", m.Name+".log") }

func (m Module) script(step string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(m.Dir, m.Service), step)
	cmd.Dir = m.repo()
	return cmd
}

// startTime tells a process from a later one with the same PID.
func startTime(pid int) (string, bool) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "", false
	}
	// The name, in parentheses, may contain spaces. State follows it; the start
	// time is field 22 of the line.
	fields := strings.Fields(string(data[strings.LastIndexByte(string(data), ')')+1:]))
	if len(fields) < 20 || fields[0] == "Z" {
		return "", false
	}
	return fields[19], true
}

// running returns the PID of the service, which leads its process group.
func (m Module) running() (int, bool) {
	data, err := os.ReadFile(m.pidFile())
	if err != nil {
		return 0, false
	}
	fields := strings.Fields(string(data))
	if len(fields) != 2 {
		return 0, false
	}
	pid, err := strconv.Atoi(fields[0])
	if err != nil || pid <= 1 {
		return 0, false
	}
	started, alive := startTime(pid)
	return pid, alive && started == fields[1]
}

func (m Module) startService(env compose.Env, machine Machine) error {
	if _, ok := m.running(); ok {
		return nil
	}
	// Otherwise the health check would pass on the wrong program.
	for _, url := range m.Health {
		if machine.Healthy(url) == nil {
			return fmt.Errorf("something else already answers at %s; stop it (perhaps %s from another checkout), then try again", url, m.Name)
		}
	}
	build := m.script("build")
	build.Stdout, build.Stderr = env.Out, env.Err
	if err := build.Run(); err != nil {
		return fmt.Errorf("building %s failed: %v; see the output above", m.Name, err)
	}
	if err := os.MkdirAll(filepath.Dir(m.pidFile()), 0o755); err != nil {
		return fmt.Errorf("cannot create the run directory: %w; check the permissions of .lab", err)
	}
	log, err := os.Create(m.logFile())
	if err != nil {
		return fmt.Errorf("cannot create the log: %w; check the permissions of .lab", err)
	}
	defer log.Close()
	run := m.script("run")
	run.Stdout, run.Stderr = log, log
	// Its own session: it outlives this command and its terminal.
	run.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := run.Start(); err != nil {
		return fmt.Errorf("cannot start %s: %w; check that %s is executable", m.Name, err, run.Path)
	}
	pid := run.Process.Pid
	started, _ := startTime(pid)
	go func() { _ = run.Wait() }() // so that running sees it end
	if err := atomicfile.Write(m.pidFile(), []byte(fmt.Sprintf("%d %s\n", pid, started)), 0o644); err != nil {
		_ = syscall.Kill(-pid, syscall.SIGTERM)
		return fmt.Errorf("cannot record the process of %s: %w; check the permissions of .lab", m.Name, err)
	}
	return nil
}

// stopService ends the service and everything in its process group.
func (m Module) stopService(env compose.Env) error {
	pid, ok := m.running()
	if !ok {
		fmt.Fprintf(env.Out, "%s is not running\n", m.Name)
		return nil
	}
	gone := func(limit time.Duration) bool {
		for start := time.Now(); time.Since(start) < limit; time.Sleep(50 * time.Millisecond) {
			if _, ok := m.running(); !ok {
				return true
			}
		}
		return false
	}
	if err := syscall.Kill(-pid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("cannot stop %s, process %d: %w; stop it yourself", m.Name, pid, err)
	}
	if !gone(stopWait) {
		fmt.Fprintf(env.Out, "%s did not stop within %s; killing it\n", m.Name, stopWait)
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		if !gone(5 * time.Second) {
			return fmt.Errorf("process %d of %s does not end; see %s", pid, m.Name, m.logFile())
		}
	}
	if err := os.Remove(m.pidFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("cannot remove %s: %w; check its permissions", m.pidFile(), err)
	}
	fmt.Fprintf(env.Out, "Stopped %s\n", m.Name)
	return nil
}

func (m Module) serviceStatus(env compose.Env) {
	if pid, ok := m.running(); ok {
		fmt.Fprintf(env.Out, "%s: running, process %d, log %s\n", m.Name, pid, m.logFile())
		return
	}
	fmt.Fprintf(env.Out, "%s: stopped\n", m.Name)
}

// logTail is the end of the log, for an error.
func (m Module) logTail() string {
	data, _ := os.ReadFile(m.logFile())
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	return strings.Join(lines[max(0, len(lines)-10):], "\n")
}
