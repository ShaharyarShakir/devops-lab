package microvm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

// Config describes the machine to boot.
type Config struct {
	Kernel    string // uncompressed guest kernel
	Rootfs    string // ext4 image, written by the guest
	VCPUs     int
	MemoryMiB int
}

// VM is a running Firecracker process.
type VM struct {
	api     api
	cmd     *exec.Cmd
	dir     string // holds the API socket
	Console string // the guest serial console
}

// start runs an empty Firecracker and waits for its API socket.
func start(ctx context.Context, console string) (*VM, error) {
	// A short directory: Unix socket paths are limited to about 100 bytes.
	dir, err := os.MkdirTemp("", "fc")
	if err != nil {
		return nil, fmt.Errorf("make the socket directory: %w; check that the temporary directory is writable", err)
	}
	out, err := os.Create(console)
	if err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("create the console log: %w; check the state directory", err)
	}
	defer out.Close()
	socket := filepath.Join(dir, "api.sock")
	cmd := exec.Command("firecracker", "--api-sock", socket)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("start firecracker: %w; run inside 'nix develop .#compute'", err)
	}
	vm := &VM{api: newAPI(socket), cmd: cmd, dir: dir, Console: console}
	for {
		if _, err := os.Stat(socket); err == nil {
			return vm, nil
		}
		select {
		case <-ctx.Done():
			vm.Stop()
			return nil, fmt.Errorf("firecracker opened no API socket: %w; see %s", ctx.Err(), console)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// Boot starts a new machine from a kernel and a root filesystem.
func Boot(ctx context.Context, c Config, console string) (*VM, error) {
	vm, err := start(ctx, console)
	if err != nil {
		return nil, err
	}
	steps := []struct {
		path string
		body any
	}{
		{"/machine-config", map[string]any{"vcpu_count": c.VCPUs, "mem_size_mib": c.MemoryMiB}},
		{"/boot-source", map[string]any{"kernel_image_path": c.Kernel, "boot_args": "console=ttyS0 reboot=k panic=1 init=/init"}},
		{"/drives/rootfs", map[string]any{"drive_id": "rootfs", "path_on_host": c.Rootfs, "is_root_device": true, "is_read_only": false}},
		{"/actions", map[string]any{"action_type": "InstanceStart"}},
	}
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

// Restore runs a snapshot in a new process. The root filesystem must be where
// it was when the snapshot was taken.
func Restore(ctx context.Context, state, memory, console string) (*VM, error) {
	vm, err := start(ctx, console)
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
	_ = vm.cmd.Wait()
	_ = os.RemoveAll(vm.dir)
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
