// Package labtest helps tests build a temporary copy of the Ansible module.
package labtest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// ModuleDir is the real Ansible module in this repository.
func ModuleDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../../modules/ansible")
}

// Module copies the module's templates into a temporary folder and returns
// it. A non-empty config file becomes .lab/config/hosts.yml.
func Module(t *testing.T, config string) string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(filepath.Join(ModuleDir(), "templates"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(ModuleDir(), path)
		if err != nil {
			return err
		}
		CopyFile(t, path, filepath.Join(root, rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if config != "" {
		CopyFile(t, config, filepath.Join(root, ".lab/config/hosts.yml"))
	}
	return root
}

// WriteConfig writes .lab/config/hosts.yml under root.
func WriteConfig(t *testing.T, root, content string) {
	t.Helper()
	write(t, filepath.Join(root, ".lab/config/hosts.yml"), []byte(content))
}

// CopyFile copies a file, creating parent folders.
func CopyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	write(t, to, data)
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
