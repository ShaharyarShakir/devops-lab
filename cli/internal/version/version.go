// Package version prints the lab version.
package version

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Print writes the first line of root/VERSION to out, as is. Without a
// VERSION file it says so and succeeds.
func Print(out io.Writer, root string) error {
	path := filepath.Join(root, "VERSION")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		_, err := fmt.Fprintln(out, "unknown (no VERSION file)")
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return readError(err)
	}
	defer file.Close()
	line, err := bufio.NewReader(file).ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return readError(err)
	}
	_, err = out.Write(line)
	return err
}

func readError(err error) error {
	return fmt.Errorf("cannot read the lab version: %w; make the file readable, for example: chmod 644 VERSION in the module folder", err)
}
