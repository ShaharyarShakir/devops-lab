package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/exercise"
	"github.com/spf13/cobra"
)

// repoRoot is the repository; ./lab starts the CLI in modules/ansible.
func repoRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Dir(wd)), nil
}

// exercises loads the exercises and the learner's progress.
func exercises() (string, []exercise.Exercise, exercise.Progress, error) {
	var progress exercise.Progress
	repo, err := repoRoot()
	if err != nil {
		return "", nil, progress, err
	}
	list, err := exercise.Load(repo)
	if err != nil {
		return "", nil, progress, err
	}
	progress, err = exercise.LoadProgress(repo)
	return repo, list, progress, err
}

func newList() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the exercises and your progress",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, list, progress, err := exercises()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(list) == 0 {
				fmt.Fprintln(out, "No exercises yet.")
				return nil
			}
			passed := 0
			for _, ex := range list {
				mark := " "
				if progress.Done(ex.ID) {
					mark = "x"
					passed++
				}
				fmt.Fprintf(out, "[%s] %-32s %-6s %s\n", mark, ex.ID, ex.Difficulty, ex.Title)
			}
			fmt.Fprintf(out, "%d of %d passed\n", passed, len(list))
			return nil
		},
	}
}
