package microvm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/guest"
)

// unpack runs in the user namespace of rootless Podman, so that the image keeps
// the file owners of the container. Arguments: tar, work directory, image, MiB,
// then lab-guest and its configuration, both empty for an image with an init.
const unpack = `set -e
rm -rf "$2"
mkdir "$2"
tar -xf "$1" -C "$2"
mkdir -p "$2/proc" "$2/sys" "$2/dev" "$2/tmp"
if [ -n "$5" ]; then
	mkdir -p "$2/.lab-guest"
	install -m 0755 "$5" "$2/.lab-guest/init"
	install -m 0644 "$6" "$2/.lab-guest/config.json"
fi
rm -f "$3"
mkfs.ext4 -q -F -d "$2" "$3" "$4"M
rm -rf "$2"`

// Rootfs describes a root filesystem to build from a Dockerfile.
type Rootfs struct {
	Context string            // directory with the Dockerfile
	Image   string            // ext4 file to write; its directory is used for work files
	SizeMiB int               // size of the filesystem; the file is sparse
	Tag     string            // name of the container image while it is built
	Agent   string            // lab-guest binary; empty when the image has its own /init
	Env     map[string]string // added to the environment of the application
}

// BuildRootfs builds the Dockerfile and writes its filesystem to an ext4 image.
func BuildRootfs(ctx context.Context, r Rootfs) error {
	dir := filepath.Dir(r.Image)
	tar := filepath.Join(dir, "rootfs.tar")
	config := ""
	name := fmt.Sprintf("lab-compute-%d-%d", os.Getpid(), containers.Add(1))
	defer os.Remove(tar)
	defer func() {
		_ = exec.Command("podman", "rm", "--ignore", name).Run()
		if r.Agent != "" {
			_ = exec.Command("podman", "rmi", "--ignore", r.Tag).Run()
		}
	}()
	if _, err := podman(ctx, "build", "--quiet", "--tag", r.Tag, r.Context); err != nil {
		return err
	}
	if r.Agent != "" {
		out, err := podman(ctx, "image", "inspect", "--format", "{{json .Config}}", r.Tag)
		if err != nil {
			return err
		}
		c, err := guestConfig(out, r.Env)
		if err != nil {
			return err
		}
		config = filepath.Join(dir, "guest.json")
		if err := os.WriteFile(config, c, 0o600); err != nil {
			return fmt.Errorf("write the guest configuration: %w; check the state directory", err)
		}
		defer os.Remove(config)
	}
	for _, args := range [][]string{
		{"create", "--name", name, r.Tag, "/init"},
		{"export", "--output", tar, name},
		{"unshare", "sh", "-c", unpack, "sh", tar, filepath.Join(dir, "rootfs.d"), r.Image, fmt.Sprint(r.SizeMiB), r.Agent, config},
	} {
		if _, err := podman(ctx, args...); err != nil {
			return err
		}
	}
	return nil
}

var containers atomic.Int64

func podman(ctx context.Context, args ...string) ([]byte, error) {
	var stdout, all bytes.Buffer
	cmd := exec.CommandContext(ctx, "podman", args...)
	cmd.Stdout, cmd.Stderr = io.MultiWriter(&stdout, &all), &all
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("podman %s: %w\n%s\nfix the error above; rootless Podman and mkfs.ext4 are required", args[0], err, all.Bytes())
	}
	return stdout.Bytes(), nil
}

// guestConfig turns the configuration of a container image into that of
// lab-guest. The environment in env wins over the image's.
func guestConfig(inspect []byte, env map[string]string) ([]byte, error) {
	var image struct {
		Entrypoint, Cmd, Env []string
		WorkingDir, User     string
	}
	if err := json.Unmarshal(inspect, &image); err != nil {
		return nil, fmt.Errorf("read the image configuration: %w; check the Podman version", err)
	}
	c := guest.Config{Args: append(image.Entrypoint, image.Cmd...), Dir: image.WorkingDir, User: image.User}
	if len(c.Args) == 0 {
		return nil, errors.New("the image starts nothing; add CMD or ENTRYPOINT to the Dockerfile")
	}
	for _, e := range image.Env {
		key, _, _ := strings.Cut(e, "=")
		if _, replaced := env[key]; !replaced {
			c.Env = append(c.Env, e)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(env)) {
		c.Env = append(c.Env, key+"="+env[key])
	}
	return json.Marshal(c)
}
