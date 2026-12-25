package lambdamicrovm

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxArtifact = 512 << 20
	maxUnpacked = 2 << 30
)

// fetchArtifact downloads s3://bucket/key from the local S3 and unpacks it into
// dir. The request is unsigned: Floci does not check signatures.
func fetchArtifact(ctx context.Context, s3, uri, dir string) error {
	m := artifactURI.FindStringSubmatch(uri)
	if m == nil {
		return fmt.Errorf("%s is not an s3://bucket/key address", uri)
	}
	key := strings.Split(m[2], "/")
	for i := range key {
		key[i] = url.PathEscape(key[i])
	}
	from := strings.TrimSuffix(s3, "/") + "/" + m[1] + "/" + strings.Join(key, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w; start the local S3 with ./lab up aws", uri, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: S3 answered %s; upload the zip first", uri, res.Status)
	}
	f, err := os.CreateTemp(filepath.Dir(dir), "artifact-*.zip")
	if err != nil {
		return fmt.Errorf("store the artifact: %w; check the state directory", err)
	}
	defer os.Remove(f.Name())
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(res.Body, maxArtifact+1))
	if err != nil {
		return fmt.Errorf("download %s: %w; try again", uri, err)
	}
	if n > maxArtifact {
		return fmt.Errorf("%s is larger than %d MiB; make it smaller", uri, maxArtifact>>20)
	}
	return unzip(f, n, dir)
}

// unzip unpacks an archive of files and directories into dir.
func unzip(r io.ReaderAt, size int64, dir string) error {
	z, err := zip.NewReader(r, size)
	if err != nil {
		return fmt.Errorf("the code artifact is not a zip file: %w; create it with zip", err)
	}
	left := int64(maxUnpacked)
	for _, f := range z.File {
		if !filepath.IsLocal(f.Name) {
			return fmt.Errorf("the code artifact holds %q, which is outside the archive; remove it", f.Name)
		}
		path := filepath.Join(dir, f.Name)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("the code artifact holds %q, which is not a regular file; zip the file itself", f.Name)
		}
		n, err := unzipFile(f, path, left)
		if err != nil {
			return fmt.Errorf("unpack %q: %w", f.Name, err)
		}
		if left -= n; left <= 0 {
			return fmt.Errorf("the code artifact unpacks to more than %d MiB; make it smaller", maxUnpacked>>20)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "Dockerfile")); err != nil {
		return fmt.Errorf("the code artifact has no Dockerfile at its top level; zip the files, not their folder")
	}
	return nil
}

func unzipFile(f *zip.File, path string, limit int64) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	in, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode().Perm()|0o600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, io.LimitReader(in, limit))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return n, err
}
