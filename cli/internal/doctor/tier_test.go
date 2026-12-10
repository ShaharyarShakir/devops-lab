package doctor

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
)

// machine is a host with all tools and the given hardware.
func machine(memKiB, tier string) Host {
	h := host("", "podman", "podman-compose")
	h.MemInfo = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("MemTotal:       " + memKiB + " kB\nMemFree: 1 kB\n")), nil
	}
	h.Getenv = func(string) string { return tier }
	return h
}

func TestTierFor(t *testing.T) {
	tests := []struct {
		gib  float64
		want string
	}{
		{7.1, ""},
		{7.3, "lite"},
		{14.3, "lite"},
		{15.4, "standard"},
		{31.2, "full"},
		{62.6, "pro"},
		{125, "max"},
		{512, "max"},
	}
	for _, tt := range tests {
		if got := tierFor(uint64(tt.gib * gib)); got != tt.want {
			t.Errorf("tierFor(%v GiB) = %q, want %q", tt.gib, got, tt.want)
		}
	}
}

func TestReportHardware(t *testing.T) {
	weak := machine("4000000", "")
	weak.CPUs = 2
	weak.DiskFree = func() (uint64, error) { return 5 * gib, nil }
	weak.KVM = func() error { return fs.ErrPermission }
	weak.GPUs = func() []string { return nil }

	unreadable := machine("", "")
	unreadable.MemInfo = func() (io.ReadCloser, error) { return nil, fs.ErrPermission }
	unreadable.DiskFree = func() (uint64, error) { return 0, errors.New("boom") }

	tests := []struct {
		name string
		host Host
		want []string
		err  string
	}{
		{
			name: "8 GB laptop",
			host: machine("7654000", ""),
			want: []string{"RAM: 7.3 GiB", "CPUs: 8", "Free disk: 100.0 GiB", "KVM: yes", "GPU: Intel", "Arch: amd64", "Tier: lite"},
		},
		{
			name: "weak",
			host: weak,
			want: []string{"Tier: none", "KVM: no", "GPU: none detected", "fewer than 4 CPUs", "free disk", "no KVM", "below the lite tier"},
		},
		{
			name: "unreadable",
			host: unreadable,
			want: []string{"RAM: unknown", "Free disk: unknown", "Tier: none", "cannot read total RAM"},
		},
		{
			name: "forced",
			host: machine("4000000", "full"),
			want: []string{"Tier: full (forced by LAB_TIER)"},
		},
		{
			name: "bad override",
			host: machine("7654000", "huge"),
			want: []string{"RAM: 7.3 GiB"},
			err:  `unknown LAB_TIER "huge"; use one of lite, standard, full, pro, max`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := reportHardware(&out, tt.host)
			for _, want := range tt.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output is missing %q:\n%s", want, out.String())
				}
			}
			switch {
			case tt.err == "" && err != nil:
				t.Errorf("unexpected error: %v", err)
			case tt.err != "" && (err == nil || !strings.HasPrefix(err.Error(), tt.err)):
				t.Errorf("error = %v, want %q", err, tt.err)
			}
		})
	}
}
