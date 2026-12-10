package exercise

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/atomicfile"
	"go.yaml.in/yaml/v3"
)

// ProgressFile is relative to the repository root.
const ProgressFile = ".lab/progress.yaml"

// Progress is what the learner has done.
type Progress struct {
	APIVersion string         `yaml:"apiVersion"`
	Passed     []string       `yaml:"passed"`
	Hints      map[string]int `yaml:"hints"` // hints shown per exercise
}

// LoadProgress returns empty progress if nothing is stored yet.
func LoadProgress(repo string) (Progress, error) {
	p := Progress{APIVersion: APIVersion, Hints: map[string]int{}}
	path := filepath.Join(repo, ProgressFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, fmt.Errorf("cannot read %s: %w; check its permissions", path, err)
	}
	if err := yaml.Unmarshal(data, &p); err != nil {
		return p, fmt.Errorf("invalid %s: %w; fix it, or delete it to start over", path, err)
	}
	if p.APIVersion != APIVersion {
		return p, fmt.Errorf("%s has apiVersion %q, not %s; update the lab, or delete the file to start over", path, p.APIVersion, APIVersion)
	}
	if p.Hints == nil {
		p.Hints = map[string]int{}
	}
	return p, nil
}

// Save stores the progress.
func (p Progress) Save(repo string) error {
	data, err := yaml.Marshal(p)
	if err != nil {
		return err
	}
	path := filepath.Join(repo, ProgressFile)
	if err := atomicfile.Write(path, data, 0o644); err != nil {
		return fmt.Errorf("cannot save %s: %w; check its permissions", path, err)
	}
	return nil
}

// Pass records the exercise as done.
func (p *Progress) Pass(id string) {
	if !p.Done(id) {
		p.Passed = append(p.Passed, id)
	}
}

// Done reports whether the exercise was passed.
func (p Progress) Done(id string) bool { return slices.Contains(p.Passed, id) }

// Current returns the first exercise not yet passed.
func (p Progress) Current(list []Exercise) (Exercise, bool) {
	for _, ex := range list {
		if !p.Done(ex.ID) {
			return ex, true
		}
	}
	return Exercise{}, false
}
