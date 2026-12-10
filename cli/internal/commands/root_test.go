package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (string, error) {
	var out bytes.Buffer
	cmd := New(args...)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

func TestHelpPrintsUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"help"}, {"-h"}, {"--help"}, {"help", "up", "--nope"}} {
		out, err := run(args...)
		if err != nil || out != usageText {
			t.Errorf("%q: got %q, %v", args, out, err)
		}
	}
}

func TestUsageListsEveryCommand(t *testing.T) {
	for _, cmd := range New().Commands() {
		if !cmd.Hidden && cmd.Name() != "help" && !strings.Contains(usageText, "\n  "+cmd.Name()) {
			t.Errorf("usage does not list %s", cmd.Name())
		}
	}
}

func TestErrorsSayHowToFix(t *testing.T) {
	for _, arg := range []string{"nope", "--nope"} {
		var out, errOut bytes.Buffer
		cmd := New(arg)
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		err := cmd.Execute()
		if err == nil {
			t.Fatalf("%s: expected an error", arg)
		}
		if msg := err.Error(); !strings.Contains(msg, arg) || !strings.Contains(msg, "./lab help") {
			t.Errorf("%s: unhelpful error: %s", arg, msg)
		}
		if out.Len() != 0 || errOut.String() != usageText {
			t.Errorf("%s: usage must go to stderr only", arg)
		}
	}
}

func TestVersionIgnoresArguments(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	out, err := run("version", "extra", "--help")
	if err != nil || out != "1.2.3\n" {
		t.Errorf("got %q, %v", out, err)
	}
}
