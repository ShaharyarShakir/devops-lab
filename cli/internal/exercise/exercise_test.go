package exercise

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const valid = `apiVersion: lab/v1alpha1
title: Ping
difficulty: easy
type: fix-config
checks:
  - run: "true"
    fail: it failed
`

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadSortsByID(t *testing.T) {
	repo := t.TempDir()
	for _, id := range []string{"ansible/02_b", "ansible/01_a"} {
		write(t, filepath.Join(repo, "exercises", id, Manifest), valid)
	}
	list, err := Load(repo)
	if err != nil || len(list) != 2 || list[0].ID != "ansible/01_a" {
		t.Fatalf("got %v, %v", list, err)
	}
	if _, err := Find(list, "ansible/02_b"); err != nil {
		t.Error(err)
	}
	if _, err := Find(list, "ansible/09"); err == nil || !strings.Contains(err.Error(), "./lab list") {
		t.Errorf("unhelpful error: %v", err)
	}
}

func TestLoadRejectsBadManifests(t *testing.T) {
	for name, data := range map[string]string{
		"apiVersion":   strings.Replace(valid, "v1alpha1", "v9", 1),
		"title":        strings.Replace(valid, "title: Ping", "", 1),
		"difficulty":   strings.Replace(valid, "easy", "trivial", 1),
		"type":         strings.Replace(valid, "fix-config", "quiz", 1),
		"run and fail": strings.Replace(valid, "fail: it failed", "fail: ''", 1),
		"invalid YAML": valid + "nope: 1\n",
		"one check":    valid[:strings.Index(valid, "checks:")],
	} {
		repo := t.TempDir()
		write(t, filepath.Join(repo, "exercises/ansible/01_a", Manifest), data)
		if _, err := Load(repo); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestProgress(t *testing.T) {
	repo := t.TempDir()
	p, err := LoadProgress(repo)
	if err != nil {
		t.Fatal(err)
	}
	p.Pass("a")
	p.Pass("a")
	p.Hints["b"] = 1
	if err := p.Save(repo); err != nil {
		t.Fatal(err)
	}
	p, err = LoadProgress(repo)
	if err != nil || len(p.Passed) != 1 || p.Hints["b"] != 1 {
		t.Fatalf("got %+v, %v", p, err)
	}
	if ex, ok := p.Current([]Exercise{{ID: "a"}, {ID: "b"}}); !ok || ex.ID != "b" {
		t.Errorf("current = %v, %v", ex.ID, ok)
	}
	write(t, filepath.Join(repo, ProgressFile), "apiVersion: other\n")
	if _, err := LoadProgress(repo); err == nil {
		t.Error("expected an apiVersion error")
	}
}
