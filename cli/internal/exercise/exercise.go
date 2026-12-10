// Package exercise loads Learn-mode exercises and tracks the learner's work.
// The format is in docs/specs/exercise-format.md.
package exercise

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// APIVersion is the version of exercise.yaml and progress.yaml.
const APIVersion = "lab/v1alpha1"

// Manifest is the file that makes a folder an exercise.
const Manifest = "exercise.yaml"

// Check is a shell command that tells whether the learner's work is right.
type Check struct {
	Run  string `yaml:"run"`
	Exit int    `yaml:"exit"` // expected exit status
	Fail string `yaml:"fail"` // what went wrong and how to fix it
}

// Exercise is one exercise.yaml.
type Exercise struct {
	ID  string `yaml:"-"` // <module>/<nn_name>
	Dir string `yaml:"-"`

	APIVersion string   `yaml:"apiVersion"`
	Title      string   `yaml:"title"`
	Difficulty string   `yaml:"difficulty"`
	Type       string   `yaml:"type"`
	Requires   []string `yaml:"requires"`
	Setup      []string `yaml:"setup"`
	Teardown   []string `yaml:"teardown"`
	Checks     []Check  `yaml:"checks"`
	Hints      []string `yaml:"hints"`
	Docs       string   `yaml:"docs"`
	Tracks     []string `yaml:"tracks"`
}

// Load returns the exercises under the repository root, sorted by ID.
func Load(repo string) ([]Exercise, error) {
	root := filepath.Join(repo, "exercises")
	paths, err := filepath.Glob(filepath.Join(root, "*", "*", Manifest))
	if err != nil {
		return nil, fmt.Errorf("cannot search %s: %w; move the repository to a path without [ ] * ?", root, err)
	}
	slices.Sort(paths)
	list := make([]Exercise, 0, len(paths))
	for _, path := range paths {
		ex, err := read(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		ex.Dir = filepath.Dir(path)
		rel, err := filepath.Rel(root, ex.Dir)
		if err != nil {
			return nil, err
		}
		ex.ID = filepath.ToSlash(rel)
		list = append(list, ex)
	}
	return list, nil
}

func read(path string) (Exercise, error) {
	var ex Exercise
	data, err := os.ReadFile(path)
	if err != nil {
		return ex, fmt.Errorf("cannot read it: %w; check its permissions", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&ex); err != nil {
		return ex, fmt.Errorf("invalid YAML: %w; see docs/specs/exercise-format.md", err)
	}
	return ex, ex.validate()
}

func (ex Exercise) validate() error {
	problem := ""
	switch {
	case ex.APIVersion != APIVersion:
		problem = "apiVersion must be " + APIVersion
	case ex.Title == "":
		problem = "title is missing"
	case !slices.Contains([]string{"easy", "medium", "hard"}, ex.Difficulty):
		problem = "difficulty must be easy, medium or hard"
	case !slices.Contains([]string{"fix-config", "fix-live", "build"}, ex.Type):
		problem = "type must be fix-config, fix-live or build"
	case len(ex.Checks) == 0:
		problem = "at least one check is required"
	}
	for _, c := range ex.Checks {
		if strings.TrimSpace(c.Run) == "" || c.Fail == "" {
			problem = "every check needs run and fail"
		}
	}
	if problem != "" {
		return fmt.Errorf("%s; see docs/specs/exercise-format.md", problem)
	}
	return nil
}

// Find returns the exercise with the ID.
func Find(list []Exercise, id string) (Exercise, error) {
	for _, ex := range list {
		if ex.ID == id {
			return ex, nil
		}
	}
	return Exercise{}, fmt.Errorf("no exercise %q; run ./lab list to see them", id)
}
