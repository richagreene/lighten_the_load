package main

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"time"
)

// Minimal ICS support, stdlib only (per the dependency ledger): SUMMARY, UID,
// DTSTART, DTEND, and simple DAILY/WEEKLY RRULEs (BYDAY, INTERVAL, UNTIL).
// The cache is read-only and replaceable; the app never writes calendar data
// anywhere but its own cache table (anti-goal 6).

type icsEvent struct {
	UID     string
	Summary string
	Start   time.Time
	End     time.Time
	AllDay  bool
	RRule   string
}

// unfoldICS joins continuation lines (RFC 5545 folds long lines with a
// leading space or tab).
func unfoldICS(r io.Reader) []string {
	var lines []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(lines) > 0 {
			lines[len(lines)-1] += line[1:]
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// parseICSTime handles the three shapes real feeds use: date-only (all-day),
// UTC-suffixed, and floating/TZID-qualified local time. TZID zones are
// treated as server-local — the server lives where the user does.
func parseICSTime(v string) (t time.Time, allDay bool, err error) {
	switch {
	case len(v) == 8:
		t, err = time.ParseInLocation("20060102", v, time.Local)
		return t, true, err
	case strings.HasSuffix(v, "Z"):
		t, err = time.Parse("20060102T150405Z", v)
		return t.Local(), false, err
	default:
		t, err = time.ParseInLocation("20060102T150405", v, time.Local)
		return t, false, err
	}
}

func parseICS(r io.Reader) []icsEvent {
	var events []icsEvent
	var cur *icsEvent
	for _, line := range unfoldICS(r) {
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		name, _, _ = strings.Cut(name, ";") // drop params like TZID/VALUE
		switch name {
		case "BEGIN":
			if value == "VEVENT" {
				cur = &icsEvent{}
			}
		case "END":
			if value == "VEVENT" && cur != nil {
				if cur.Summary != "" && !cur.Start.IsZero() {
					if cur.End.IsZero() {
						cur.End = cur.Start
					}
					events = append(events, *cur)
				}
				cur = nil
			}
		case "UID":
			if cur != nil {
				cur.UID = value
			}
		case "SUMMARY":
			if cur != nil {
				cur.Summary = strings.NewReplacer(`\,`, ",", `\;`, ";", `\\`, `\`).Replace(value)
			}
		case "DTSTART":
			if cur != nil {
				if t, allDay, err := parseICSTime(value); err == nil {
					cur.Start, cur.AllDay = t, allDay
				}
			}
		case "DTEND":
			if cur != nil {
				if t, _, err := parseICSTime(value); err == nil {
					cur.End = t
				}
			}
		case "RRULE":
			if cur != nil {
				cur.RRule = value
			}
		}
	}
	return events
}

type rrule struct {
	freq     string
	interval int
	byday    map[time.Weekday]bool
	until    time.Time // zero = none
}

var icsWeekdays = map[string]time.Weekday{
	"SU": time.Sunday, "MO": time.Monday, "TU": time.Tuesday, "WE": time.Wednesday,
	"TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday,
}

func parseRRule(v string) rrule {
	r := rrule{interval: 1, byday: map[time.Weekday]bool{}}
	for _, part := range strings.Split(v, ";") {
		key, val, _ := strings.Cut(part, "=")
		switch key {
		case "FREQ":
			r.freq = val
		case "INTERVAL":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				r.interval = n
			}
		case "BYDAY":
			for _, d := range strings.Split(val, ",") {
				// tolerate ordinal prefixes like 2MO by taking the last two chars
				if len(d) >= 2 {
					if wd, ok := icsWeekdays[d[len(d)-2:]]; ok {
						r.byday[wd] = true
					}
				}
			}
		case "UNTIL":
			if t, _, err := parseICSTime(val); err == nil {
				r.until = t
			}
		}
	}
	return r
}

// Occurrence is one calendar row for one day — the shape the cache stores.
type Occurrence struct {
	UID     string
	Date    string
	Start   string // "15:04", "" for all-day
	End     string
	Title   string
	AllDay  bool
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// expandEvents turns parsed events into per-day occurrences inside
// [from, to] (inclusive date strings). Unrecognized recurrence frequencies
// fall back to the base occurrence only.
func expandEvents(events []icsEvent, from, to time.Time) []Occurrence {
	var out []Occurrence
	from, to = startOfDay(from), startOfDay(to)
	for _, ev := range events {
		dur := ev.End.Sub(ev.Start)
		emit := func(day time.Time) {
			start := time.Date(day.Year(), day.Month(), day.Day(),
				ev.Start.Hour(), ev.Start.Minute(), 0, 0, time.Local)
			occ := Occurrence{
				UID: ev.UID, Date: day.Format(dateLayout), Title: ev.Summary, AllDay: ev.AllDay,
			}
			if !ev.AllDay {
				occ.Start = start.Format("15:04")
				occ.End = start.Add(dur).Format("15:04")
			}
			out = append(out, occ)
		}
		base := startOfDay(ev.Start)
		if ev.RRule == "" {
			if !base.Before(from) && !base.After(to) {
				emit(base)
			}
			continue
		}
		rule := parseRRule(ev.RRule)
		if rule.freq != "DAILY" && rule.freq != "WEEKLY" {
			if !base.Before(from) && !base.After(to) {
				emit(base)
			}
			continue
		}
		if len(rule.byday) == 0 {
			rule.byday[ev.Start.Weekday()] = true
		}
		for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
			if day.Before(base) {
				continue
			}
			if !rule.until.IsZero() && day.After(startOfDay(rule.until)) {
				continue
			}
			days := int(day.Sub(base).Hours() / 24)
			switch rule.freq {
			case "DAILY":
				if days%rule.interval != 0 {
					continue
				}
			case "WEEKLY":
				if !rule.byday[day.Weekday()] {
					continue
				}
				if (days/7)%rule.interval != 0 {
					continue
				}
			}
			emit(day)
		}
	}
	return out
}

// eventMinutesInWindow is how much of the waking window [s, e) a timed event
// consumes, in minutes. All-day events consume nothing (they carry no hours).
func eventMinutesInWindow(startHM, endHM string, s, e int) int {
	start, err := parseHM(startHM)
	if err != nil {
		return 0
	}
	end, err := parseHM(endHM)
	if err != nil {
		return 0
	}
	if end < start {
		end = e // crosses midnight: consumes through day end
	}
	if start < s {
		start = s
	}
	if end > e {
		end = e
	}
	if end <= start {
		return 0
	}
	return end - start
}
