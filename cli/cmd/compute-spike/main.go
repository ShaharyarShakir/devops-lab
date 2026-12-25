// Command compute-spike boots one Firecracker microVM from a Dockerfile,
// snapshots it, and restores it in a new process. It needs /dev/kvm and no
// root. Run it from the repository root; see modules/compute/README.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/microvm"
)

func main() {
	module := flag.String("module", "modules/compute", "directory with the guest Dockerfile")
	state := flag.String("state", ".lab/compute", "directory for images, snapshot and logs")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if err := run(ctx, *module, *state); err != nil {
		fmt.Fprintln(os.Stderr, "compute-spike:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, module, state string) error {
	kernel := os.Getenv("LAB_VMLINUX")
	if kernel == "" {
		return errors.New("LAB_VMLINUX is not set; run inside 'nix develop .#compute'")
	}
	kvm, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open /dev/kvm: %w; enable virtualisation and add your user to the kvm group", err)
	}
	kvm.Close()
	dir, err := filepath.Abs(state)
	if err == nil {
		err = os.MkdirAll(dir, 0o700) // the memory file holds all guest RAM
	}
	if err != nil {
		return fmt.Errorf("make %s: %w; choose another -state directory", state, err)
	}
	path := func(name string) string { return filepath.Join(dir, name) }

	fmt.Println("building the root filesystem")
	if err := microvm.BuildRootfs(ctx, microvm.Rootfs{
		Context: module, Image: path("rootfs.ext4"), SizeMiB: 64, Tag: "localhost/lab-compute-spike",
	}); err != nil {
		return err
	}

	for _, log := range []string{"boot.log", "restore.log"} {
		if err := os.Remove(path(log)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove the old log: %w; check the -state directory", err)
		}
	}

	began := time.Now()
	vm, err := microvm.Boot(ctx, microvm.Config{Kernel: kernel, Rootfs: path("rootfs.ext4"), VCPUs: 1, MemoryMiB: 128, Dir: dir}, path("boot.log"))
	if err != nil {
		return err
	}
	defer vm.Stop()
	if _, err := vm.WaitTick(ctx, 1); err != nil {
		return err
	}
	fmt.Printf("booted: first tick after %s\n", since(began))
	if _, err := vm.WaitTick(ctx, 3); err != nil {
		return err
	}

	began = time.Now()
	if err := vm.Snapshot(ctx, path("vm.state"), path("vm.mem")); err != nil {
		return err
	}
	fmt.Printf("snapshot: written in %s\n", since(began))
	before, err := vm.WaitTick(ctx, 3)
	if err != nil {
		return err
	}
	last := before[len(before)-1]
	vm.Stop()

	began = time.Now()
	restored, err := microvm.Restore(ctx, dir, path("vm.state"), path("vm.mem"), path("restore.log"))
	if err != nil {
		return err
	}
	defer restored.Stop()
	after, err := restored.WaitTick(ctx, last+1)
	if err != nil {
		return err
	}
	if after[0] <= 1 {
		return fmt.Errorf("the guest rebooted instead of resuming; see %s", restored.Console)
	}
	fmt.Printf("restored: tick %d after tick %d, in %s\n", after[0], last, since(began))
	return nil
}

func since(t time.Time) time.Duration { return time.Since(t).Round(time.Millisecond) }
