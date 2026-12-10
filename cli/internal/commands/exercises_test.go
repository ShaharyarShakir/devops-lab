package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResetUnknownExerciseDoesNotResetTheLab(t *testing.T) {
	module := filepath.Join(t.TempDir(), "modules", "ansible")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(module)
	if _, err := run("reset", "ansible/nope"); err == nil || !strings.Contains(err.Error(), "./lab list") {
		t.Errorf("got %v", err)
	}
}
