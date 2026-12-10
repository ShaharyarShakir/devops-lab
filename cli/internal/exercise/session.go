package exercise

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Runner runs the modules that exercises need.
type Runner interface {
	// Up starts the module; it is safe to repeat.
	Up(module string) error
	// Run runs script with sh where the module's exercises run, with dir as
	// the working folder, and returns its output and exit status.
	Run(module, dir, script string) (output []byte, status int, err error)
}

// Session does the learner's actions on exercises.
type Session struct {
	Repo   string
	Out    io.Writer
	Runner Runner

	up map[string]bool // modules already started
}

// Module is the first part of the exercise's ID. It decides where commands run:
// in the Ansible tool container for "ansible", on the host otherwise.
func (ex Exercise) Module() string {
	name, _, _ := strings.Cut(ex.ID, "/")
	return name
}

// Modules are the modules the exercise starts: its requires list, or its ID
// prefix when that list is empty.
func (ex Exercise) Modules() []string {
	if len(ex.Requires) > 0 {
		return ex.Requires
	}
	return []string{ex.Module()}
}

// WorkDir is the folder the learner edits.
func (s *Session) WorkDir(ex Exercise) string {
	return filepath.Join(s.Repo, "workspace", filepath.FromSlash(ex.ID))
}

// Start copies the exercise to the workspace and runs its setup, unless that is
// done already.
func (s *Session) Start(ex Exercise) error {
	if err := s.ensureUpAll(ex); err != nil {
		return err
	}
	dir := s.WorkDir(ex)
	if _, err := os.Stat(dir); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("cannot check %s: %w; check its permissions", dir, err)
	}
	fmt.Fprintf(s.Out, "Starting %s: %s\n", ex.ID, ex.Title)
	if err := copyFiles(ex.Dir, dir); err != nil {
		os.RemoveAll(dir) // retry from scratch next time
		return fmt.Errorf("cannot create %s: %w; check permissions and free disk space", dir, err)
	}
	if err := s.runAll(ex, "setup", ex.Setup); err != nil {
		os.RemoveAll(dir)
		return err
	}
	fmt.Fprintf(s.Out, "Edit the files in %s\n", dir)
	return nil
}

// Check starts the exercise if needed and runs its checks, stopping at the
// first that fails.
func (s *Session) Check(ex Exercise) (bool, error) {
	if err := s.Start(ex); err != nil {
		return false, err
	}
	for _, check := range ex.Checks {
		out, status, err := s.Runner.Run(ex.Module(), s.WorkDir(ex), check.Run)
		if err != nil {
			return false, err
		}
		if status != check.Exit {
			s.Out.Write(out)
			fmt.Fprintf(s.Out, "\nNot yet: %s\n", check.Fail)
			return false, nil
		}
	}
	return true, nil
}

// Teardown undoes the exercise's setup.
func (s *Session) Teardown(ex Exercise) error {
	if len(ex.Teardown) == 0 {
		return nil
	}
	if err := s.ensureUpAll(ex); err != nil {
		return err
	}
	return s.runAll(ex, "teardown", ex.Teardown)
}

// Reset tears the exercise down, discards the learner's copy and starts again.
func (s *Session) Reset(ex Exercise) error {
	if err := s.Teardown(ex); err != nil {
		return err
	}
	if err := os.RemoveAll(s.WorkDir(ex)); err != nil {
		return fmt.Errorf("cannot delete %s: %w; check its permissions", s.WorkDir(ex), err)
	}
	return s.Start(ex)
}

func (s *Session) ensureUpAll(ex Exercise) error {
	for _, module := range ex.Modules() {
		if err := s.ensureUp(module); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) ensureUp(module string) error {
	if s.up[module] {
		return nil
	}
	if err := s.Runner.Up(module); err != nil {
		return err
	}
	if s.up == nil {
		s.up = map[string]bool{}
	}
	s.up[module] = true
	return nil
}

// runAll runs setup or teardown commands, in the exercise's own folder because
// the learner's copy may be broken.
func (s *Session) runAll(ex Exercise, what string, scripts []string) error {
	for _, script := range scripts {
		out, status, err := s.Runner.Run(ex.Module(), ex.Dir, script)
		if err != nil {
			return err
		}
		if status != 0 {
			s.Out.Write(out)
			check := "./lab ping"
			if !slices.Contains(ex.Modules(), "ansible") {
				check = "./lab status " + ex.Modules()[0]
			}
			return fmt.Errorf("%s of %s failed with status %d; see the output above, and check the module with %s", what, ex.ID, status, check)
		}
	}
	return nil
}

// copyFiles copies the files of an exercise, without its manifest.
func copyFiles(from, to string) error {
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil || rel == "." || rel == Manifest {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o644)
	})
}
