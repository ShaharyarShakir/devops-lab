package doctor

import (
	"fmt"
	"slices"
	"strings"
)

// Meets fails unless the machine's tier, or LAB_TIER, is at least need.
func Meets(h Host, need string) error {
	ids := tierIDs()
	want := slices.Index(ids, need)
	if want < 0 {
		return fmt.Errorf("unknown tier %q in module.yaml; use one of %s", need, strings.Join(ids, ", "))
	}
	have := h.Getenv("LAB_TIER")
	if have == "" {
		total, err := memTotal(h)
		if err != nil {
			return fmt.Errorf("cannot read total RAM: %w; set LAB_TIER=<tier> to choose a tier", err)
		}
		have = tierFor(total)
	} else if !slices.Contains(ids, have) {
		return fmt.Errorf("unknown LAB_TIER %q; use one of %s, or unset it", have, strings.Join(ids, ", "))
	}
	if slices.Index(ids, have) < want {
		return fmt.Errorf("this module needs the %s tier (%d GB RAM); add RAM, or set LAB_TIER=%s to try anyway", need, tiers[want].ram, need)
	}
	return nil
}
