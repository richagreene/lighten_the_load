package main

import (
	"strings"
	"testing"
)

// --- M3: ladder, cues, blocks, and the G9 schema lock ---

func TestQuestionDueDayFifteen(t *testing.T) {
	if questionDue(1, "2026-07-01", "2026-07-14") { // day 14 of the window
		t.Fatal("affirmation appeared inside the 14-day window")
	}
	if !questionDue(1, "2026-07-01", "2026-07-15") { // day 15
		t.Fatal("affirmation absent on day 15")
	}
	if !questionDue(1, "2026-07-01", "2026-08-20") { // long idle: still just due
		t.Fatal("affirmation absent well past the window")
	}
	if questionDue(lineDone, "2026-07-01", "2026-08-01") {
		t.Fatal("affirmation offered after the ladder finished")
	}
	if questionDue(1, "", "2026-07-15") {
		t.Fatal("affirmation offered before the window ever opened")
	}
}

func TestLadderAutoStartsOnFirstRead(t *testing.T) {
	s := newTestStore(t)
	line, since, err := s.ProtocolState("2026-07-13")
	if err != nil {
		t.Fatal(err)
	}
	if line != 1 || since != "2026-07-13" {
		t.Fatalf("first read = line %d since %q, want line 1 opening today", line, since)
	}
	// A later read does not move the window.
	_, since2, err := s.ProtocolState("2026-07-20")
	if err != nil {
		t.Fatal(err)
	}
	if since2 != "2026-07-13" {
		t.Fatalf("window start moved on re-read: %q", since2)
	}
}

func TestHoldingAdvancesExactlyOneLine(t *testing.T) {
	s := newTestStore(t)
	if _, _, err := s.ProtocolState("2026-07-01"); err != nil {
		t.Fatal(err)
	}
	if err := s.AnswerLine(1, true, "2026-07-16"); err != nil {
		t.Fatal(err)
	}
	line, since, err := s.ProtocolState("2026-07-16")
	if err != nil {
		t.Fatal(err)
	}
	if line != 2 || since != "2026-07-16" {
		t.Fatalf("after holding: line %d since %q, want line 2 opening today", line, since)
	}
	// The double-tap: answering line 1 again is a quiet no-op.
	if err := s.AnswerLine(1, true, "2026-07-16"); err != nil {
		t.Fatal(err)
	}
	if line, _, _ := s.ProtocolState("2026-07-16"); line != 2 {
		t.Fatalf("stale answer advanced the ladder: line %d", line)
	}
	// Answering before the window has run is also a no-op (G8: no skipping).
	if err := s.AnswerLine(2, true, "2026-07-17"); err != nil {
		t.Fatal(err)
	}
	if line, _, _ := s.ProtocolState("2026-07-17"); line != 2 {
		t.Fatalf("early answer advanced the ladder: line %d", line)
	}
}

func TestGiveItMoreTimeReopensWindowWithoutAdvancing(t *testing.T) {
	s := newTestStore(t)
	if _, _, err := s.ProtocolState("2026-07-01"); err != nil {
		t.Fatal(err)
	}
	if err := s.AnswerLine(1, false, "2026-07-16"); err != nil {
		t.Fatal(err)
	}
	line, since, err := s.ProtocolState("2026-07-16")
	if err != nil {
		t.Fatal(err)
	}
	if line != 1 || since != "2026-07-16" {
		t.Fatalf("after extending: line %d since %q, want line 1 with a fresh window", line, since)
	}
	if questionDue(line, since, "2026-07-17") {
		t.Fatal("question returned the day after extending")
	}
}

// Establishing a time-occupying line materializes one ordinary block row —
// the item-14 join — and it lands in drafts and the meter like any block.
func TestEstablishingStillnessPlacesABlock(t *testing.T) {
	s := newTestStore(t)
	if err := s.SetSetting("protocol_line", "5"); err != nil { // stillness active
		t.Fatal(err)
	}
	if err := s.SetSetting("protocol_since", "2026-07-01"); err != nil {
		t.Fatal(err)
	}
	if err := s.AnswerLine(5, true, "2026-07-16"); err != nil {
		t.Fatal(err)
	}
	blocks, err := s.ListBlocks()
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 1 || blocks[0].Title != "Stillness" || blocks[0].DurationMin != 30 {
		t.Fatalf("stillness block not materialized: %+v", blocks)
	}
	// It shows up in the draft and the capacity arithmetic for any day.
	day, err := s.BlocksForDay("2026-07-17")
	if err != nil {
		t.Fatal(err)
	}
	if len(day["morning"]) != 1 {
		t.Fatalf("stillness absent from morning draft: %+v", day)
	}
	min, err := s.BlockMinutes("2026-07-17")
	if err != nil {
		t.Fatal(err)
	}
	if min != 30 {
		t.Fatalf("block minutes = %d, want 30", min)
	}
}

func TestBlocksRecurByWeekday(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.CreateBlock("Train", 60, "afternoon", weekdaysMWF); err != nil {
		t.Fatal(err)
	}
	mon, err := s.BlocksForDay("2026-07-13") // a Monday
	if err != nil {
		t.Fatal(err)
	}
	if len(mon["afternoon"]) != 1 {
		t.Fatal("Train absent on Monday")
	}
	tue, err := s.BlocksForDay("2026-07-14")
	if err != nil {
		t.Fatal(err)
	}
	if len(tue["afternoon"]) != 0 {
		t.Fatal("Train present on Tuesday")
	}
	if min, _ := s.BlockMinutes("2026-07-14"); min != 0 {
		t.Fatalf("Tuesday block minutes = %d, want 0", min)
	}
}

func TestCueSelectionCapsAtThreeAndPrefersRecent(t *testing.T) {
	s, e := 7*60, 22*60 // 07:00-22:00
	// All eleven lines established: eligible cues are capped at 3 for the
	// whole day, chosen newest-established first (11, 10, 8 — 9 has none).
	evening := 21*60 + 30 // inside line 1/2's window (E-60..E) — but they lost the cap
	if got := cuesFor(lineDone, evening, s, e, "07:00"); len(got) != 0 {
		t.Fatalf("capped-out lines still cued: %+v", got)
	}
	// Line 11's window is E-120..E-60.
	if got := cuesFor(lineDone, 20*60+30, s, e, "07:00"); len(got) != 1 || got[0].Line != 11 {
		t.Fatalf("evening-analog cue missing: %+v", got)
	}
	// Early ladder: active line 3 cues in the first hour, plus line 1's %s
	// substitution an hour before day end.
	if got := cuesFor(3, 7*60+10, s, e, "07:00"); len(got) != 1 || got[0].Line != 3 {
		t.Fatalf("active line 3 cue missing in first hour: %+v", got)
	}
	got := cuesFor(3, 21*60+30, s, e, "07:00")
	if len(got) != 2 {
		t.Fatalf("want lines 2 and 1 in the last hour: %+v", got)
	}
	for _, c := range got {
		if c.Line == 1 && !strings.Contains(c.Sentence, "07:00") {
			t.Fatalf("wake cue did not state the user's clock: %q", c.Sentence)
		}
	}
}

func TestCueSentencesPassCopyRules(t *testing.T) {
	banned := []string{"overdue", "missed", "failed", "behind", "you haven't",
		"don't forget", "still pending", "streak"}
	for i, l := range ladder {
		text := strings.ToLower(l.text + " " + l.cue)
		for _, b := range banned {
			if strings.Contains(text, b) {
				t.Errorf("line %d contains banned vocabulary %q", i+1, b)
			}
		}
		if l.block != nil && !validDuration(l.block.durationMin) {
			t.Errorf("line %d block breaks chip law: %d", i+1, l.block.durationMin)
		}
	}
}

// The G9 acceptance test, executable: the schema must contain no per-day,
// per-line completion shape — in fact no protocol storage at all beyond two
// settings and ordinary blocks. This locks the schema's whole table set so a
// compliance record cannot appear without failing the suite.
func TestG9SchemaHoldsNoComplianceRecord(t *testing.T) {
	s := newTestStore(t)
	rows, err := s.db.Query(`SELECT name, sql FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	// Every table here was admitted deliberately against the data model.
	// calendar_event carries dates and clock times, but of commitments —
	// it has no line reference and no completion state.
	allowed := map[string]bool{
		"task": true, "day": true, "setting": true, "recurring_block": true,
		"calendar_event": true, "sqlite_sequence": true,
	}
	for rows.Next() {
		var name, ddl string
		if err := rows.Scan(&name, &ddl); err != nil {
			t.Fatal(err)
		}
		if !allowed[name] {
			t.Errorf("unexpected table %q — the G9 schema set is closed", name)
		}
		low := strings.ToLower(ddl)
		if name == "recurring_block" {
			for _, forbidden := range []string{"state", "date", "roll", "kept", "done", "count"} {
				if strings.Contains(low, forbidden) {
					t.Errorf("recurring_block DDL contains %q — blocks must hold no per-day state", forbidden)
				}
			}
		}
		if strings.Contains(low, "line") || strings.Contains(low, "protocol") ||
			strings.Contains(low, "streak") || strings.Contains(low, "adherence") {
			t.Errorf("table %q DDL references protocol state: %s", name, ddl)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}