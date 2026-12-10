package version

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The expected output is what the Bash command printed.
func TestPrint(t *testing.T) {
	text := func(content string) func(string) error {
		return func(path string) error { return os.WriteFile(path, []byte(content), 0o644) }
	}
	for name, test := range map[string]struct {
		create func(string) error
		want   string
	}{
		"missing":    {func(string) error { return nil }, "unknown (no VERSION file)\n"},
		"directory":  {func(path string) error { return os.Mkdir(path, 0o755) }, "unknown (no VERSION file)\n"},
		"first line": {text("1.2\n9\n"), "1.2\n"},
		"no newline": {text("1.2"), "1.2"},
		"empty":      {text(""), ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := test.create(filepath.Join(root, "VERSION")); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			if err := Print(&out, root); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out.String() != test.want {
				t.Errorf("got %q, want %q", out.String(), test.want)
			}
		})
	}
}

func TestPrintUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any file")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	err := Print(&out, root)
	if err == nil || !strings.Contains(err.Error(), "chmod") {
		t.Errorf("got error %v, want one that says how to fix it", err)
	}
	if out.Len() != 0 {
		t.Errorf("unexpected output %q", out.String())
	}
}
