package exercise

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatchChecksAgainAfterASaveAndAdvances(t *testing.T) {
	s, ex, f, out := newSession(t)
	f.fails["one"] = 1
	waits := 0
	wait := func(context.Context) error {
		waits++
		if waits == 2 { // nothing changed on the first wait
			delete(f.fails, "one")
			write(t, filepath.Join(s.WorkDir(ex), "files/site.yml"), "fixed now\n")
		}
		if waits > 2 {
			return errors.New("did not advance")
		}
		return nil
	}
	if err := s.Watch(context.Background(), []Exercise{ex}, Progress{APIVersion: APIVersion, Hints: map[string]int{}}, wait); err != nil {
		t.Fatal(err)
	}
	if waits != 2 || !strings.Contains(out.String(), "All exercises passed.") {
		t.Errorf("%d waits, output: %s", waits, out)
	}
	p, err := LoadProgress(s.Repo)
	if err != nil || !p.Done(ex.ID) {
		t.Errorf("progress %+v, %v", p, err)
	}
	if got := f.ran[len(f.ran)-1]; got != "teardown" {
		t.Errorf("last command %q", got)
	}
}
