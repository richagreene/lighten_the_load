package main

import (
	"fmt"
	"strings"
)

// parseHM turns a "07:00"-style setting into minutes since midnight.
func parseHM(v string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(v, "%d:%d", &h, &m); err != nil {
		return 0, fmt.Errorf("bad time %q: %w", v, err)
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("bad time %q", v)
	}
	return h*60 + m, nil
}

// availableMinutes is the waking window. Calendar commitments subtract from
// this once M3 lands; a misconfigured window clamps to zero rather than
// erroring at render time.
func availableMinutes(dayStart, dayEnd string) (int, error) {
	start, err := parseHM(dayStart)
	if err != nil {
		return 0, err
	}
	end, err := parseHM(dayEnd)
	if err != nil {
		return 0, err
	}
	if end < start {
		return 0, nil
	}
	return end - start, nil
}

// formatDur renders minutes the way the meter speaks: "4h 30m", "7h", "45m".
func formatDur(min int) string {
	if min <= 0 {
		return "0m"
	}
	h, m := min/60, min%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dh %dm", h, m)
	}
}

// meter is the capacity state for one day: arithmetic, not judgment.
type meter struct {
	Statement  string // the single line of copy
	OverBudget bool
	FillPct    int // filled portion of the bar
	OverPct    int // hatched overflow portion
}

func buildMeter(plannedMin, availableMin int) meter {
	m := meter{OverBudget: plannedMin > availableMin}
	if m.OverBudget {
		m.Statement = fmt.Sprintf("Planned %s · %s fits today",
			formatDur(plannedMin), formatDur(availableMin))
	} else {
		m.Statement = fmt.Sprintf("Planned %s · %s free",
			formatDur(plannedMin), formatDur(availableMin-plannedMin))
	}
	scale := plannedMin
	if availableMin > scale {
		scale = availableMin
	}
	if scale <= 0 {
		return m
	}
	fill := plannedMin
	if availableMin < fill {
		fill = availableMin
	}
	m.FillPct = fill * 100 / scale
	m.OverPct = (plannedMin - fill) * 100 / scale
	return m
}

// splitDomains parses the `domains` setting (comma list) into chips.
func splitDomains(v string) []string {
	var out []string
	for _, d := range strings.Split(v, ",") {
		if d = strings.TrimSpace(d); d != "" {
			out = append(out, d)
		}
	}
	return out
}
