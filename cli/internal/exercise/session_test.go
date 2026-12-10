package exercise

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fake is a module whose commands succeed unless listed in fails.
type fake struct {
	ups   int
	upped []string
	ran   []string
	fails map[string]int
}

func (f *fake) Up(module string) error {
	f.ups++
	f.upped = append(f.upped, module)
	return nil
}

func (f *fake) Run(_, _, script string) ([]byte, int, error) {
	f.ran = append(f.ran, script)
	return []byte("output of " + script + "\n"), f.fails[script], nil
}

func newSession(t *testing.T) (*Session, Exercise, *fake, *bytes.Buffer) {
	t.Helper()
	repo := t.TempDir()
	dir := filepath.Join(repo, "exercises/ansible/01_a")
	write(t, filepath.Join(dir, Manifest), valid)
	write(t, filepath.Join(dir, "files/site.yml"), "broken\n")
	ex := Exercise{
		ID: "ansible/01_a", Dir: dir, Setup: []string{"setup"}, Teardown: []string{"teardown"},
		Checks: []Check{{Run: "one", Fail: "fix one"}, {Run: "two", Exit: 2, Fail: "fix two"}},
	}
	f := &fake{fails: map[string]int{"two": 2}}
	out := &bytes.Buffer{}
	return &Session{Repo: repo, Out: out, Runner: f}, ex, f, out
}

func TestCheckStartsOnceAndKeepsTheLearnersFiles(t *testing.T) {
	s, ex, f, _ := newSession(t)
	site := filepath.Join(s.WorkDir(ex), "files/site.yml")
	for range 2 {
		if ok, err := s.Check(ex); !ok || err != nil {
			t.Fatalf("got %v, %v", ok, err)
		}
		write(t, site, "fixed\n")
	}
	if want := []string{"setup", "one", "two", "one", "two"}; !slices.Equal(f.ran, want) || f.ups != 1 {
		t.Errorf("ran %v, %d ups", f.ran, f.ups)
	}
	if data, _ := os.ReadFile(site); string(data) != "fixed\n" {
		t.Errorf("learner's file overwritten: %q", data)
	}
	if _, err := os.Stat(filepath.Join(s.WorkDir(ex), Manifest)); err == nil {
		t.Error("the manifest was copied")
	}

	f.ran = nil
	if err := s.Reset(ex); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(site); string(data) != "broken\n" || !slices.Equal(f.ran, []string{"teardown", "setup"}) {
		t.Errorf("after reset: %q, ran %v", data, f.ran)
	}
}

func TestCheckExplainsFailure(t *testing.T) {
	s, ex, f, out := newSession(t)
	f.fails["one"] = 1
	ok, err := s.Check(ex)
	if ok || err != nil {
		t.Fatalf("got %v, %v", ok, err)
	}
	if !strings.Contains(out.String(), "output of one") || !strings.Contains(out.String(), "Not yet: fix one") {
		t.Errorf("output: %s", out)
	}
	if slices.Contains(f.ran, "two") {
		t.Error("later checks ran")
	}
}

func TestFailedSetupIsRetried(t *testing.T) {
	s, ex, f, _ := newSession(t)
	f.fails["setup"] = 1
	if err := s.Start(ex); err == nil || !strings.Contains(err.Error(), "./lab ping") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(s.WorkDir(ex)); err == nil {
		t.Error("the workspace was left behind")
	}
}

func TestStartsEachRequiredModule(t *testing.T) {
	s, ex, f, _ := newSession(t)
	ex.ID, ex.Requires = "terraform/01_a", []string{"aws", "containers"}
	if err := s.Start(ex); err != nil {
		t.Fatal(err)
	}
	if err := s.Teardown(ex); err != nil {
		t.Fatal(err)
	}
	if want := []string{"aws", "containers"}; !slices.Equal(f.upped, want) {
		t.Errorf("started %v, want %v", f.upped, want)
	}
}

func TestStartsTheIDPrefixWithoutRequires(t *testing.T) {
	s, ex, f, _ := newSession(t)
	if err := s.Start(ex); err != nil {
		t.Fatal(err)
	}
	if want := []string{"ansible"}; !slices.Equal(f.upped, want) {
		t.Errorf("started %v, want %v", f.upped, want)
	}
}

func TestFailedSetupNamesTheRequiredModule(t *testing.T) {
	s, ex, f, _ := newSession(t)
	ex.ID, ex.Requires = "terraform/01_a", []string{"aws"}
	f.fails["setup"] = 1
	if err := s.Start(ex); err == nil || !strings.Contains(err.Error(), "./lab status aws") {
		t.Fatalf("got %v", err)
	}
}
