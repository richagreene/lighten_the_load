package main

import (
	"strings"
	"testing"
	"time"
)

// --- M4: ICS parsing, expansion, and calendar capacity ---

const sampleICS = "BEGIN:VCALENDAR\r\n" +
	"BEGIN:VEVENT\r\n" +
	"UID:standup@work\r\n" +
	"SUMMARY:Standup\\, daily sync\r\n" +
	"DTSTART;TZID=Europe/Berlin:20260706T090000\r\n" +
	"DTEND;TZID=Europe/Berlin:20260706T093000\r\n" +
	"RRULE:FREQ=WEEKLY;BYDAY=MO,WE,FR\r\n" +
	"END:VEVENT\r\n" +
	"BEGIN:VEVENT\r\n" +
	"UID:dentist@home\r\n" +
	"SUMMARY:Dentist with a very long descrip\r\n" +
	" tion that got folded\r\n" +
	"DTSTART:20260713T140000\r\n" +
	"DTEND:20260713T150000\r\n" +
	"END:VEVENT\r\n" +
	"BEGIN:VEVENT\r\n" +
	"UID:holiday@home\r\n" +
	"SUMMARY:Public holiday\r\n" +
	"DTSTART;VALUE=DATE:20260714\r\n" +
	"END:VEVENT\r\n" +
	"BEGIN:VEVENT\r\n" +
	"UID:retired@work\r\n" +
	"SUMMARY:Old series\r\n" +
	"DTSTART:20260601T100000\r\n" +
	"DTEND:20260601T110000\r\n" +
	"RRULE:FREQ=WEEKLY;BYDAY=MO;UNTIL=20260701T000000Z\r\n" +
	"END:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func day(s string) time.Time {
	t, err := time.ParseInLocation(dateLayout, s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestParseICSHandlesFoldingEscapesAndForms(t *testing.T) {
	events := parseICS(strings.NewReader(sampleICS))
	if len(events) != 4 {
		t.Fatalf("parsed %d events, want 4", len(events))
	}
	if events[0].Summary != "Standup, daily sync" {
		t.Fatalf("escaped comma mangled: %q", events[0].Summary)
	}
	if events[1].Summary != "Dentist with a very long description that got folded" {
		t.Fatalf("folded line mangled: %q", events[1].Summary)
	}
	if !events[2].AllDay {
		t.Fatal("VALUE=DATE event not recognized as all-day")
	}
}

func TestExpandWeeklyByDayWithinWindow(t *testing.T) {
	events := parseICS(strings.NewReader(sampleICS))
	occs := expandEvents(events, day("2026-07-13"), day("2026-07-19")) // Mon-Sun

	var standups, dentist, holiday, retired []Occurrence
	for _, o := range occs {
		switch o.UID {
		case "standup@work":
			standups = append(standups, o)
		case "dentist@home":
			dentist = append(dentist, o)
		case "holiday@home":
			holiday = append(holiday, o)
		case "retired@work":
			retired = append(retired, o)
		}
	}
	if len(standups) != 3 { // Mon 13, Wed 15, Fri 17
		t.Fatalf("weekly MO,WE,FR expanded to %d occurrences: %+v", len(standups), standups)
	}
	if standups[0].Date != "2026-07-13" || standups[0].Start != "09:00" || standups[0].End != "09:30" {
		t.Fatalf("first standup wrong: %+v", standups[0])
	}
	if len(dentist) != 1 || dentist[0].Date != "2026-07-13" {
		t.Fatalf("one-off event wrong: %+v", dentist)
	}
	if len(holiday) != 1 || !holiday[0].AllDay || holiday[0].Start != "" {
		t.Fatalf("all-day occurrence wrong: %+v", holiday)
	}
	if len(retired) != 0 {
		t.Fatalf("UNTIL ignored — expanded %+v", retired)
	}
}

func TestExpandDailyAndInterval(t *testing.T) {
	ics := "BEGIN:VEVENT\r\nUID:pills\r\nSUMMARY:Vitamins\r\n" +
		"DTSTART:20260713T080000\r\nDTEND:20260713T080500\r\n" +
		"RRULE:FREQ=DAILY;INTERVAL=2\r\nEND:VEVENT\r\n"
	occs := expandEvents(parseICS(strings.NewReader(ics)), day("2026-07-13"), day("2026-07-17"))
	if len(occs) != 3 { // 13, 15, 17
		t.Fatalf("every-2-days expanded to %d: %+v", len(occs), occs)
	}
}

func TestEventMinutesInWindow(t *testing.T) {
	s, e := 7*60, 22*60
	if got := eventMinutesInWindow("09:00", "10:30", s, e); got != 90 {
		t.Fatalf("in-window event = %d, want 90", got)
	}
	if got := eventMinutesInWindow("06:00", "08:00", s, e); got != 60 {
		t.Fatalf("clamped start = %d, want 60", got)
	}
	if got := eventMinutesInWindow("21:00", "23:30", s, e); got != 60 {
		t.Fatalf("clamped end = %d, want 60", got)
	}
	if got := eventMinutesInWindow("05:00", "06:30", s, e); got != 0 {
		t.Fatalf("outside window = %d, want 0", got)
	}
	if got := eventMinutesInWindow("23:00", "01:00", s, e); got != 0 {
		t.Fatalf("midnight-crossing evening event = %d, want 0 (starts past day end)", got)
	}
}

func TestReplaceEventsSwapsTheCache(t *testing.T) {
	s := newTestStore(t)
	first := []Occurrence{
		{UID: "a", Date: "2026-07-13", Start: "09:00", End: "09:30", Title: "Standup"},
		{UID: "b", Date: "2026-07-14", Title: "Holiday", AllDay: true},
	}
	if err := s.ReplaceEvents(first); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.EventCount(); n != 2 {
		t.Fatalf("cache holds %d, want 2", n)
	}
	// A refetch replaces everything — no duplicates, no orphans.
	if err := s.ReplaceEvents(first[:1]); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.EventCount(); n != 1 {
		t.Fatalf("cache holds %d after replace, want 1", n)
	}
	events, err := s.EventsForDay("2026-07-13")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Title != "Standup" || events[0].Start != "09:00" {
		t.Fatalf("day read wrong: %+v", events)
	}
	if empty, _ := s.EventsForDay("2026-07-14"); len(empty) != 0 {
		t.Fatalf("replaced day still has events: %+v", empty)
	}
}