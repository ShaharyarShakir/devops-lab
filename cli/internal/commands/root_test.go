package commands

import (
	"bytes"
	"strings"
	"testing"
)

func run(args ...string) (string, error) {
	var out bytes.Buffer
	cmd := New()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

func TestNoArgumentsPrintsHelp(t *testing.T) {
	out, err := run()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "Local DevOps lab") {
		t.Errorf("help text missing, got:\n%s", out)
	}
}

func TestErrorsSayHowToFix(t *testing.T) {
	for _, arg := range []string{"nope", "--nope"} {
		_, err := run(arg)
		if err == nil {
			t.Fatalf("%s: expected an error", arg)
		}
		if msg := err.Error(); !strings.Contains(msg, arg) || !strings.Contains(msg, "lab --help") {
			t.Errorf("%s: unhelpful error: %s", arg, msg)
		}
	}
}
