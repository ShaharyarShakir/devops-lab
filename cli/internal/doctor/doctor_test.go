package doctor

import (
	"bytes"
	"io"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

// host fakes a machine that has the given tools.
func host(osRelease string, present ...string) Host {
	return Host{
		OSRelease: func() (io.ReadCloser, error) {
			if osRelease == "" {
				return nil, fs.ErrNotExist
			}
			return io.NopCloser(strings.NewReader(osRelease)), nil
		},
		LookPath: func(name string) (string, error) {
			if slices.Contains(present, name) {
				return "/bin/" + name, nil
			}
			return "", fs.ErrNotExist
		},
		Rootless: func() string {
			if slices.Contains(present, "podman") {
				return "Rootless=true"
			}
			return ""
		},
		MemInfo: func() (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader("MemTotal: 16000000 kB\n")), nil
		},
		CPUs:     8,
		DiskFree: func() (uint64, error) { return 100 * gib, nil },
		KVM:      func() error { return nil },
		GPUs:     func() []string { return []string{"Intel"} },
		Arch:     "amd64",
		Getenv:   func(string) string { return "" },
	}
}

// The expected tool lines and failures match the former Bash `./lab doctor`;
// the hardware report follows them (see tier_test.go).
func TestRun(t *testing.T) {
	const nixos = "NAME=NixOS\nPRETTY_NAME=\"NixOS 26.05\"\n"
	tests := []struct {
		name    string
		host    Host
		want    string
		missing string
	}{
		{
			name: "all tools",
			host: host(nixos, "podman", "podman-compose", "ssh", "ssh-keygen"),
			want: "OS: NixOS 26.05\n/bin/podman\n/bin/podman-compose\n/bin/ssh\n/bin/ssh-keygen\nRootless=true\n",
		},
		{
			name:    "no podman",
			host:    host(nixos, "podman-compose", "ssh", "ssh-keygen"),
			want:    "OS: NixOS 26.05\n/bin/podman-compose\n/bin/ssh\n/bin/ssh-keygen\n",
			missing: "podman is required",
		},
		{
			name:    "no podman-compose",
			host:    host(nixos, "podman", "ssh", "ssh-keygen"),
			want:    "OS: NixOS 26.05\n/bin/podman\n/bin/ssh\n/bin/ssh-keygen\nRootless=true\n",
			missing: "podman-compose is required",
		},
		{
			name: "ssh is not required",
			host: host(nixos, "podman", "podman-compose"),
			want: "OS: NixOS 26.05\n/bin/podman\n/bin/podman-compose\nRootless=true\n",
		},
		{
			name: "no os-release",
			host: host("", "podman", "podman-compose"),
			want: "OS: Linux\n/bin/podman\n/bin/podman-compose\nRootless=true\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Run(&out, tt.host)
			if !strings.HasPrefix(out.String(), tt.want+"RAM: ") {
				t.Errorf("output:\n%s\nwant prefix:\n%s", out.String(), tt.want)
			}
			switch {
			case tt.missing == "" && err != nil:
				t.Errorf("unexpected error: %v", err)
			case tt.missing != "" && (err == nil || !strings.HasPrefix(err.Error(), tt.missing+";")):
				t.Errorf("error = %v, want %q with a fix", err, tt.missing)
			}
		})
	}
}
