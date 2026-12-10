package commands

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/exercise"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/lifecycle"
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

// ansibleModule runs exercises on the Ansible module, the only one so far.
type ansibleModule struct{ env compose.Env }

// Up starts the hosts, showing the build output only if that fails.
func (m ansibleModule) Up() error {
	var log bytes.Buffer
	env := m.env
	env.Out, env.Err = &log, &log
	fmt.Fprintln(m.env.Out, "Starting the lab hosts...")
	if err := lifecycle.Up(env); err != nil {
		m.env.Out.Write(log.Bytes())
		return fmt.Errorf("cannot start the lab hosts: %w; see the output above", err)
	}
	return nil
}

func (m ansibleModule) Run(dir, script string) ([]byte, int, error) {
	return compose.CaptureForge(m.env, dir, []string{
		"ANSIBLE_INVENTORY=/workspace/" + inventoryFile,
		"ANSIBLE_HOST_KEY_CHECKING=False",
		"ANSIBLE_RETRY_FILES_ENABLED=False",
		"ANSIBLE_PYTHON_INTERPRETER=auto_silent",
	}, script)
}

func newSession(cmd *cobra.Command, repo string) (*exercise.Session, error) {
	env, err := composeEnv(cmd)
	if err != nil {
		return nil, err
	}
	return &exercise.Session{Repo: repo, Out: cmd.OutOrStdout(), Runner: ansibleModule{env}}, nil
}

// pick returns the exercise named in args, or else the current one.
func pick(list []exercise.Exercise, progress exercise.Progress, args []string) (exercise.Exercise, error) {
	if len(args) > 0 {
		return exercise.Find(list, args[0])
	}
	if ex, ok := progress.Current(list); ok {
		return ex, nil
	}
	return exercise.Exercise{}, errors.New("no exercise left to do; name one, as ./lab list shows it")
}

func newVerify() *cobra.Command {
	return &cobra.Command{
		Use:   "verify [EXERCISE]",
		Short: "Check an exercise, the current one by default",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, list, progress, err := exercises()
			if err != nil {
				return err
			}
			ex, err := pick(list, progress, args)
			if err != nil {
				return err
			}
			session, err := newSession(cmd, repo)
			if err != nil {
				return err
			}
			ok, err := session.Check(ex)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("%s is not solved; edit %s and verify again, or run ./lab hint %s", ex.ID, session.WorkDir(ex), ex.ID)
			}
			progress.Pass(ex.ID)
			if err := progress.Save(repo); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Passed: %s\n", ex.ID)
			return nil
		},
	}
}

func newHint() *cobra.Command {
	return &cobra.Command{
		Use:   "hint [EXERCISE]",
		Short: "Show one more hint",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, list, progress, err := exercises()
			if err != nil {
				return err
			}
			ex, err := pick(list, progress, args)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			shown := min(progress.Hints[ex.ID]+1, len(ex.Hints))
			progress.Hints[ex.ID] = shown
			if err := progress.Save(repo); err != nil {
				return err
			}
			fmt.Fprintln(out, ex.ID)
			for i, hint := range ex.Hints[:shown] {
				fmt.Fprintf(out, "Hint %d/%d: %s\n", i+1, len(ex.Hints), hint)
			}
			if shown == len(ex.Hints) && ex.Docs != "" {
				fmt.Fprintf(out, "Docs: %s\n", ex.Docs)
			}
			return nil
		},
	}
}

// resetExercise handles "reset <exercise>".
func resetExercise(cmd *cobra.Command, id string) error {
	repo, list, _, err := exercises()
	if err != nil {
		return err
	}
	ex, err := exercise.Find(list, id)
	if err != nil {
		return err
	}
	session, err := newSession(cmd, repo)
	if err != nil {
		return err
	}
	return session.Reset(ex)
}

func newWatch() *cobra.Command {
	return &cobra.Command{
		Use:   "watch",
		Short: "Check the current exercise on every save and move on when it passes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repo, list, progress, err := exercises()
			if err != nil {
				return err
			}
			session, err := newSession(cmd, repo)
			if err != nil {
				return err
			}
			return session.Watch(context.Background(), list, progress, func(context.Context) error {
				time.Sleep(time.Second)
				return nil
			})
		},
	}
}
