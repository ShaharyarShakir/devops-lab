package microvm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/guest"
)

// Config describes the machine to boot.
type Config struct {
	Kernel    string // uncompressed guest kernel
	Rootfs    string // ext4 image, written by the guest
	VCPUs     int
	MemoryMiB int
	Dir       string // working directory; relative paths in a snapshot resolve here
	Init      string // first process in the guest; /init when empty
	Vsock     bool   // give the guest a vsock device, for Dial
}

// vsockName is relative, so that machines restored from one snapshot in
// different directories do not share a socket.
const vsockName = "v.sock"

// VM is a running Firecracker process.
type VM struct {
	api     api
	cmd     *exec.Cmd
	dir     string // holds the API socket and a short link to the working directory
	done    chan struct{}
	Console string // the guest serial console
}

// start runs an empty Firecracker in work and waits for its API socket.
func start(ctx context.Context, work, console string) (*VM, error) {
	work, err := filepath.Abs(work)
	if err != nil {
		return nil, fmt.Errorf("find the working directory: %w; run from an existing directory", err)
	}
	// A short directory: Unix socket paths are limited to about 100 bytes.
	dir, err := os.MkdirTemp("", "fc")
	if err != nil {
		return nil, fmt.Errorf("make the socket directory: %w; check that the temporary directory is writable", err)
	}
	if err := os.Symlink(work, filepath.Join(dir, "work")); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("link the working directory: %w; check that the temporary directory is writable", err)
	}
	// Append: a resumed machine continues its log.
	out, err := os.OpenFile(console, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("create the console log: %w; check the state directory", err)
	}
	defer out.Close()
	socket := filepath.Join(dir, "api.sock")
	cmd := exec.Command("firecracker", "--api-sock", socket)
	cmd.Stdout, cmd.Stderr = out, out
	cmd.Dir = work
	// Ctrl-C must not reach the machines before their owner stops them.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("start firecracker: %w; run inside 'nix develop .#compute'", err)
	}
	vm := &VM{api: newAPI(socket), cmd: cmd, dir: dir, done: make(chan struct{}), Console: console}
	go func() {
		_ = cmd.Wait()
		close(vm.done)
	}()
	for {
		if _, err := os.Stat(socket); err == nil {
			return vm, nil
		}
		select {
		case <-vm.done:
			vm.Stop()
			return nil, fmt.Errorf("firecracker stopped at once; see %s", console)
		case <-ctx.Done():
			vm.Stop()
			return nil, fmt.Errorf("firecracker opened no API socket: %w; see %s", ctx.Err(), console)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// Boot starts a new machine from a kernel and a root filesystem.
func Boot(ctx context.Context, c Config, console string) (*VM, error) {
	vm, err := start(ctx, c.Dir, console)
	if err != nil {
		return nil, err
	}
	init := c.Init
	if init == "" {
		init = "/init"
	}
	type step struct {
		path string
		body any
	}
	steps := []step{
		{"/machine-config", map[string]any{"vcpu_count": c.VCPUs, "mem_size_mib": c.MemoryMiB}},
		{"/boot-source", map[string]any{"kernel_image_path": c.Kernel, "boot_args": "console=ttyS0 reboot=k panic=1 init=" + init}},
		{"/drives/rootfs", map[string]any{"drive_id": "rootfs", "path_on_host": c.Rootfs, "is_root_device": true, "is_read_only": false}},
	}
	if c.Vsock {
		steps = append(steps, step{"/vsock", map[string]any{"guest_cid": 3, "uds_path": vsockName}})
	}
	steps = append(steps, step{"/actions", map[string]any{"action_type": "InstanceStart"}})
	for _, s := range steps {
		if err := vm.api.call(ctx, http.MethodPut, s.path, s.body); err != nil {
			vm.Stop()
			return nil, err
		}
	}
	return vm, nil
}

// Snapshot pauses the machine and writes its state and memory. The machine
// stays paused. The root filesystem is not part of the snapshot.
func (vm *VM) Snapshot(ctx context.Context, state, memory string) error {
	if err := vm.api.call(ctx, http.MethodPatch, "/vm", map[string]any{"state": "Paused"}); err != nil {
		return err
	}
	return vm.api.call(ctx, http.MethodPut, "/snapshot/create", map[string]any{
		"snapshot_type": "Full", "snapshot_path": state, "mem_file_path": memory,
	})
}

// Restore runs a snapshot in a new process in work. The root filesystem must be
// where it was when the snapshot was taken; a relative path is relative to work.
func Restore(ctx context.Context, work, state, memory, console string) (*VM, error) {
	vm, err := start(ctx, work, console)
	if err != nil {
		return nil, err
	}
	err = vm.api.call(ctx, http.MethodPut, "/snapshot/load", map[string]any{
		"snapshot_path": state,
		"mem_backend":   map[string]any{"backend_type": "File", "backend_path": memory},
		"resume_vm":     true,
	})
	if err != nil {
		vm.Stop()
		return nil, err
	}
	return vm, nil
}

// Stop kills the machine. It is safe to call twice.
func (vm *VM) Stop() {
	_ = vm.cmd.Process.Kill()
	<-vm.done
	_ = os.RemoveAll(vm.dir)
}

// Done is closed when the machine has stopped, by Stop or by itself.
func (vm *VM) Done() <-chan struct{} { return vm.done }

// Pid is the Firecracker process.
func (vm *VM) Pid() int { return vm.cmd.Process.Pid }

// Dial connects to a vsock port in the guest.
func (vm *VM) Dial(ctx context.Context, port int) (net.Conn, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", filepath.Join(vm.dir, "work", vsockName))
	if err != nil {
		return nil, fmt.Errorf("reach the guest: %w; see %s", err, vm.Console)
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	if _, err = fmt.Fprintf(c, "CONNECT %d\n", port); err == nil {
		var reply string
		if reply, err = guest.ReadLine(c); err == nil && !strings.HasPrefix(reply, "OK ") {
			err = fmt.Errorf("unexpected answer %q", reply)
		}
	}
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("nothing listens on guest vsock port %d: %w; see %s", port, err, vm.Console)
	}
	return c, nil
}

var tickLine = regexp.MustCompile(`(?m)^tick (\d+)\r?$`)

func ticks(console []byte) []int {
	var n []int
	for _, m := range tickLine.FindAllSubmatch(console, -1) {
		v, err := strconv.Atoi(string(m[1]))
		if err == nil {
			n = append(n, v)
		}
	}
	return n
}

// WaitTick waits until the guest has counted to at least min and returns every
// count seen on this console.
func (vm *VM) WaitTick(ctx context.Context, min int) ([]int, error) {
	for {
		data, err := os.ReadFile(vm.Console)
		if err != nil {
			return nil, fmt.Errorf("read the console log: %w; check the state directory", err)
		}
		if n := ticks(data); len(n) > 0 && n[len(n)-1] >= min {
			return n, nil
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(fmt.Errorf("the guest did not reach tick %d; see %s", min, vm.Console), ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// RemoveSocket clears the vsock socket of a machine that stopped in dir;
// Firecracker does not start when it exists.
func RemoveSocket(dir string) error {
	if err := os.Remove(filepath.Join(dir, vsockName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove the old vsock socket: %w; check the state directory", err)
	}
	return nil
}
