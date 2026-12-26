package lambdamicrovm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/guest"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/microvm"
)

// Machine is a running microVM.
type Machine interface {
	// Dial connects to a TCP port in the guest.
	Dial(ctx context.Context, port int) (net.Conn, error)
	// Snapshot pauses the machine for good and saves it in its directory.
	Snapshot(ctx context.Context) error
	Stop()
	Done() <-chan struct{}
}

// Backend makes machines. A machine lives in one directory; an image is the
// directory of a machine that was snapshotted.
type Backend interface {
	// Boot builds the Dockerfile in source and starts it in dir.
	Boot(ctx context.Context, source, dir, tag string, env map[string]string, memoryMiB int) (Machine, error)
	// Clone starts a copy of the snapshot in image, in the new directory dir.
	Clone(ctx context.Context, image, dir string) (Machine, error)
	// Resume starts the snapshot in dir again, in place.
	Resume(ctx context.Context, dir string) (Machine, error)
}

// Firecracker is the real Backend.
type Firecracker struct {
	Kernel string // uncompressed guest kernel
	Agent  string // lab-guest binary
	CPUs   int    // of the host
}

// Files in a machine's directory. The root filesystem is relative in the
// snapshot, so every clone uses its own.
const (
	rootfsFile  = "rootfs.ext4"
	stateFile   = "vm.state"
	memoryFile  = "vm.mem"
	pidFile     = "firecracker.pid"
	consoleFile = "console.log"
	diskMiB     = 4096 // sparse
)

type firecracker struct {
	*microvm.VM
	dir string
}

func (m firecracker) Dial(ctx context.Context, port int) (net.Conn, error) {
	c, err := m.VM.Dial(ctx, guest.Port)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	if err := guest.Connect(c, port); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (m firecracker) Snapshot(ctx context.Context) error {
	hold, err := m.VM.Dial(ctx, guest.Port)
	if err != nil {
		return err
	}
	defer hold.Close()
	stop := context.AfterFunc(ctx, func() { hold.Close() })
	defer stop()
	if err := guest.Hold(hold); err != nil {
		return fmt.Errorf("prepare the guest for a snapshot: %w; if an older lab-compute built the image, build it again", err)
	}
	// The machine may be running from the previous snapshot: replace the files,
	// never write into them.
	state, memory := filepath.Join(m.dir, stateFile), filepath.Join(m.dir, memoryFile)
	if err := m.VM.Snapshot(ctx, state+".new", memory+".new"); err != nil {
		return err
	}
	return errors.Join(os.Rename(state+".new", state), os.Rename(memory+".new", memory))
}

// started records the process, so that KillStale can find it after a crash.
func (f Firecracker) started(vm *microvm.VM, dir string) (Machine, error) {
	if err := os.WriteFile(filepath.Join(dir, pidFile), []byte(strconv.Itoa(vm.Pid())), 0o600); err != nil {
		vm.Stop()
		return nil, fmt.Errorf("record the firecracker process: %w; check the state directory", err)
	}
	return firecracker{vm, dir}, nil
}

// Boot implements Backend.
func (f Firecracker) Boot(ctx context.Context, source, dir, tag string, env map[string]string, memoryMiB int) (Machine, error) {
	rootfs := filepath.Join(dir, rootfsFile)
	err := microvm.BuildRootfs(ctx, microvm.Rootfs{Context: source, Image: rootfs, SizeMiB: diskMiB, Tag: tag, Agent: f.Agent, Env: env})
	if err != nil {
		return nil, err
	}
	vm, err := microvm.Boot(ctx, microvm.Config{
		Kernel: f.Kernel, Rootfs: rootfsFile, VCPUs: f.vcpus(memoryMiB), MemoryMiB: memoryMiB,
		Dir: dir, Init: guest.InitPath, Vsock: true,
	}, filepath.Join(dir, consoleFile))
	if err != nil {
		return nil, err
	}
	return f.started(vm, dir)
}

// vcpus is AWS's peak: four times one vCPU per 2 GiB, within the host's CPUs.
func (f Firecracker) vcpus(memoryMiB int) int {
	return max(1, min(memoryMiB/512, f.CPUs))
}

// Clone implements Backend.
func (f Firecracker) Clone(ctx context.Context, image, dir string) (Machine, error) {
	// A reflink where the filesystem has them, otherwise a sparse copy.
	out, err := exec.CommandContext(ctx, "cp", "--reflink=auto", "--sparse=always",
		filepath.Join(image, rootfsFile), filepath.Join(dir, rootfsFile)).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("copy the root filesystem: %w: %s; free some disk space", err, out)
	}
	return f.restore(ctx, image, dir)
}

// Resume implements Backend.
func (f Firecracker) Resume(ctx context.Context, dir string) (Machine, error) {
	return f.restore(ctx, dir, dir)
}

func (f Firecracker) restore(ctx context.Context, from, dir string) (Machine, error) {
	if err := microvm.RemoveSocket(dir); err != nil {
		return nil, err
	}
	vm, err := microvm.Restore(ctx, dir, filepath.Join(from, stateFile), filepath.Join(from, memoryFile), filepath.Join(dir, consoleFile))
	if err != nil {
		return nil, err
	}
	if err := setClock(ctx, func() (net.Conn, error) { return vm.Dial(ctx, guest.Port) }); err != nil {
		vm.Stop()
		return nil, fmt.Errorf("set the guest clock: %w", err)
	}
	return f.started(vm, dir)
}

const (
	clockTries   = 20
	clockTimeout = 2 * time.Second // for one try
	clockPause   = 50 * time.Millisecond
)

// setClock sets the clock of a machine that was just restored, and waits until
// connections to it are safe; see guest.Hold. The reset can take the connection
// used here too, so it tries again.
func setClock(ctx context.Context, dial func() (net.Conn, error)) error {
	for try := 1; ; try++ {
		c, err := dial()
		if err == nil {
			_ = c.SetDeadline(time.Now().Add(clockTimeout))
			err = guest.SetClock(c, now())
			c.Close()
		}
		var refused guest.Refused
		if err == nil || errors.As(err, &refused) || try == clockTries {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(clockPause):
		}
	}
}

// killStale stops machines that a lab-compute that crashed left in dir.
func killStale(dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, "*", pidFile))
	for _, f := range files {
		data, _ := os.ReadFile(f)
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil || pid <= 1 {
			continue
		}
		// The number may belong to another process by now.
		cwd, _ := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
		comm, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
		if cwd == filepath.Dir(f) && strings.TrimSpace(string(comm)) == "firecracker" {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}
}
