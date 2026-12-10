package doctor

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

const (
	gib = 1 << 30
	// ramSlack allows for memory the firmware and GPU reserve: an "8 GB"
	// machine reports about 7.3 GiB.
	ramSlack = 0.9
	// Below these, doctor warns. They do not affect the tier.
	minCPUs     = 4
	minFreeDisk = 20 * gib
)

// tiers is ordered from smallest to largest; see docs/specs/tiers.md.
var tiers = []struct {
	id  string
	ram uint64
}{
	{"lite", 8},
	{"standard", 16},
	{"full", 32},
	{"pro", 64},
	{"max", 128},
}

// tierFor returns the largest tier that fits in the total RAM, or "".
func tierFor(total uint64) string {
	id := ""
	for _, t := range tiers {
		if float64(total) >= ramSlack*float64(t.ram*gib) {
			id = t.id
		}
	}
	return id
}

func tierIDs() []string {
	ids := make([]string, len(tiers))
	for i, t := range tiers {
		ids[i] = t.id
	}
	return ids
}

// reportHardware prints the hardware and the tier. It fails only on a bad
// override: missing or weak hardware is a warning.
func reportHardware(w io.Writer, h Host) error {
	var warnings []string
	warn := func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}

	total, memErr := memTotal(h)
	if memErr != nil {
		fmt.Fprintln(w, "RAM: unknown")
		warn("cannot read total RAM (%v); set LAB_TIER=<tier> to choose a tier", memErr)
	} else {
		fmt.Fprintf(w, "RAM: %.1f GiB\n", float64(total)/gib)
	}

	fmt.Fprintf(w, "CPUs: %d\n", h.CPUs)
	if h.CPUs < minCPUs {
		warn("fewer than %d CPUs; expect slow labs, and run one at a time", minCPUs)
	}

	if free, err := h.DiskFree(); err != nil {
		fmt.Fprintln(w, "Free disk: unknown")
		warn("cannot read free disk space (%v); check it with df -h", err)
	} else {
		fmt.Fprintf(w, "Free disk: %.1f GiB\n", float64(free)/gib)
		if free < minFreeDisk {
			warn("less than %d GiB free disk; free some space, for example with podman system prune", minFreeDisk/gib)
		}
	}

	if err := h.KVM(); err != nil {
		fmt.Fprintln(w, "KVM: no")
		warn("no KVM (%v), so no VMs or microVMs; enable virtualization in the firmware and give your user access to /dev/kvm", err)
	} else {
		fmt.Fprintln(w, "KVM: yes")
	}

	gpu := "none detected"
	if names := h.GPUs(); len(names) > 0 {
		gpu = strings.Join(names, ", ")
	}
	fmt.Fprintf(w, "GPU: %s\n", gpu)
	fmt.Fprintf(w, "Arch: %s\n", h.Arch)

	var tierErr error
	forced := h.Getenv("LAB_TIER")
	switch {
	case forced != "" && slices.Contains(tierIDs(), forced):
		fmt.Fprintf(w, "Tier: %s (forced by LAB_TIER)\n", forced)
	case forced != "":
		tierErr = fmt.Errorf("unknown LAB_TIER %q; use one of %s, or unset it", forced, strings.Join(tierIDs(), ", "))
	case tierFor(total) != "":
		fmt.Fprintf(w, "Tier: %s\n", tierFor(total))
	default:
		fmt.Fprintln(w, "Tier: none")
		if memErr == nil {
			warn("below the lite tier (%d GB RAM); labs may not fit, add RAM or set LAB_TIER=lite to try", tiers[0].ram)
		}
	}

	for _, message := range warnings {
		fmt.Fprintln(w, "Warning: "+message)
	}
	return tierErr
}

// memTotal reads MemTotal, given in KiB, from /proc/meminfo.
func memTotal(h Host) (uint64, error) {
	f, err := h.MemInfo()
	if err != nil {
		return 0, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			kib, err := strconv.ParseUint(fields[1], 10, 64)
			return kib * 1024, err
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return 0, errors.New("no MemTotal in /proc/meminfo")
}
