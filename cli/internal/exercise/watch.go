package exercise

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// Watch checks the current exercise each time the learner's files change, or
// wait returns for another reason, and moves on when it passes. wait blocks
// between looks and returns an error to stop.
func (s *Session) Watch(ctx context.Context, list []Exercise, progress Progress, wait func(context.Context) error) error {
	for {
		ex, ok := progress.Current(list)
		if !ok {
			fmt.Fprintln(s.Out, "All exercises passed.")
			return nil
		}
		if err := s.Start(ex); err != nil {
			return err
		}
		// Taken before the check, so an edit made during it is not missed.
		before, err := fingerprint(s.WorkDir(ex))
		if err != nil {
			return err
		}
		passed, err := s.Check(ex)
		if err != nil {
			return err
		}
		if passed {
			// Hints may have been taken in another terminal meanwhile.
			if progress, err = LoadProgress(s.Repo); err != nil {
				return err
			}
			progress.Pass(ex.ID)
			if err := progress.Save(s.Repo); err != nil {
				return err
			}
			fmt.Fprintf(s.Out, "Passed: %s\n\n", ex.ID)
			if err := s.Teardown(ex); err != nil {
				return err
			}
			continue
		}
		fmt.Fprintf(s.Out, "Watching %s; save a file to check again. Hint: ./lab hint. Stop: Ctrl-C.\n", s.WorkDir(ex))
		for now := before; now == before; {
			if err := wait(ctx); err != nil {
				return nil // stopped by the learner
			}
			if now, err = fingerprint(s.WorkDir(ex)); err != nil {
				return err
			}
		}
	}
}

// fingerprint changes when a file under dir is added, removed or saved.
// Editor swap and backup files are ignored.
func fingerprint(dir string) (string, error) {
	var b strings.Builder
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil // gone since it was listed
		}
		fmt.Fprintf(&b, "%s %d %d\n", path, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("cannot watch %s: %w; run ./lab reset for this exercise", dir, err)
	}
	return b.String(), nil
}
