package microvm

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// unpack runs in the user namespace of rootless Podman, so that the image keeps
// the file owners of the container. Arguments: tar, work directory, image, MiB.
const unpack = `set -e
rm -rf "$2"
mkdir "$2"
tar -xf "$1" -C "$2"
rm -f "$3"
mkfs.ext4 -q -F -d "$2" "$3" "$4"M
rm -rf "$2"`

// BuildRootfs builds the Dockerfile in context and writes its filesystem to an
// ext4 image of the given size.
func BuildRootfs(ctx context.Context, buildContext, image string, sizeMiB int) error {
	const tag = "localhost/lab-compute-spike"
	dir := filepath.Dir(image)
	tar := filepath.Join(dir, "rootfs.tar")
	name := fmt.Sprintf("lab-compute-spike-%d", os.Getpid())
	defer os.Remove(tar)
	defer func() { _ = exec.Command("podman", "rm", "--ignore", name).Run() }()
	for _, args := range [][]string{
		{"build", "--quiet", "--tag", tag, buildContext},
		{"create", "--name", name, tag, "/init"},
		{"export", "--output", tar, name},
		{"unshare", "sh", "-c", unpack, "sh", tar, filepath.Join(dir, "rootfs.d"), image, fmt.Sprint(sizeMiB)},
	} {
		if out, err := exec.CommandContext(ctx, "podman", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("podman %s: %w\n%s\nfix the error above; rootless Podman and mkfs.ext4 are required", args[0], err, out)
		}
	}
	return nil
}
