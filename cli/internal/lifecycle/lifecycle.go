// Package lifecycle implements the commands that start a lab module.
package lifecycle

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labhosts"
)

const studioPassword = "STUDIO_PASSWORD"

// originals are started if the host configuration cannot be listed.
var originals = []string{"atlas", "beacon", "ledger", "vaultbox"}

// Up creates the SSH key if needed, then builds and starts the managed hosts.
func Up(env compose.Env) error {
	if err := prepare(env); err != nil {
		return err
	}
	return start(env, hostNames(env))
}

// Studio starts the managed hosts and browser VS Code, first adding a
// STUDIO_PASSWORD to .env if it has none.
func Studio(env compose.Env) error {
	if err := prepare(env); err != nil {
		return err
	}
	// Before start: compose.Command would supply a placeholder password.
	if err := ensureStudioPassword(env); err != nil {
		return err
	}
	if err := start(env, append(hostNames(env), "studio")); err != nil {
		return err
	}
	fmt.Fprintln(env.Out)
	fmt.Fprintln(env.Out, "Studio:    http://127.0.0.1:8443")
	fmt.Fprintln(env.Out, "Semaphore: http://127.0.0.1:3000 (if running)")
	fmt.Fprintln(env.Out, "Read STUDIO_PASSWORD from .env locally to sign in.")
	return nil
}

// prepare checks for the tools before anything is written, then creates the key.
func prepare(env compose.Env) error {
	if _, err := compose.Command(env); err != nil {
		return err
	}
	return compose.EnsureKey(env)
}

func start(env compose.Env, services []string) error {
	for _, args := range [][]string{append([]string{"up", "-d", "--build"}, services...), {"ps"}} {
		cmd, err := compose.Command(env, args...)
		if err != nil {
			return err
		}
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

// hostNames lists the managed hosts, creating the default configuration if
// there is none, as ./lab hosts does.
func hostNames(env compose.Env) []string {
	var hosts []labhosts.Host
	err := labhosts.EnsureConfig(env.Root)
	if err == nil {
		hosts, err = labhosts.Load(env.Root)
	}
	if err != nil {
		fmt.Fprintf(env.Err, "Warning: cannot list hosts: %v\n", err)
	}
	if len(hosts) == 0 {
		fmt.Fprintf(env.Err, "Warning: starting the original hosts; check %s with ./lab hosts\n", labhosts.ConfigPath)
		return append([]string(nil), originals...)
	}
	names := make([]string, len(hosts))
	for i, h := range hosts {
		names[i] = h.Name
	}
	return names
}

// ensureStudioPassword appends a random password to .env unless it has one. It
// never prints the password or changes existing lines.
func ensureStudioPassword(env compose.Env) error {
	path := filepath.Join(env.Root, ".env")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s is missing; create it with SEMAPHORE_ADMIN_PASSWORD and SEMAPHORE_ACCESS_KEY_ENCRYPTION first (see README.md)", path)
	}
	if err != nil {
		return fmt.Errorf("cannot read %s: %w; check its permissions", path, err)
	}
	if compose.DotenvSets(string(data), studioPassword) {
		return nil
	}

	secret := make([]byte, 24)
	if _, err := rand.Read(secret); err != nil {
		return fmt.Errorf("cannot generate a Studio password: %w; set %s in %s yourself", err, studioPassword, path)
	}
	if err := appendPrivate(path, "\n"+studioPassword+"="+hex.EncodeToString(secret)+"\n"); err != nil {
		return fmt.Errorf("cannot write %s: %w; check its owner and permissions", path, err)
	}
	fmt.Fprintln(env.Out, "Generated STUDIO_PASSWORD in .env. Read it locally to sign in.")
	return nil
}

// appendPrivate restricts path to its owner, then appends text to it.
func appendPrivate(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	err = f.Chmod(0o600)
	if err == nil {
		_, err = f.WriteString(text)
	}
	return errors.Join(err, f.Close())
}
