package lifecycle

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/labtest"
)

// A container entrypoint whose #! is not the first line fails with
// "Exec format error".
func TestEntrypointsStartWithShebang(t *testing.T) {
	found := 0
	modules := filepath.Dir(labtest.ModuleDir())
	err := filepath.WalkDir(modules, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "entrypoint.sh" {
			return err
		}
		found++
		data, err := os.ReadFile(path)
		if err == nil && !strings.HasPrefix(string(data), "#!") {
			t.Errorf("%s: move the #! line to the very first line", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Error("no entrypoint scripts found; update this test")
	}
}
