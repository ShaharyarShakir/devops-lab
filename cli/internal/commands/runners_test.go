package commands

import "testing"

func TestRunOnHost(t *testing.T) {
	dir := t.TempDir()
	out, status, err := runOnHost(dir, "pwd; echo bad >&2; exit 3")
	if err != nil || status != 3 || string(out) != dir+"\nbad\n" {
		t.Errorf("got %q, %d, %v", out, status, err)
	}
}
