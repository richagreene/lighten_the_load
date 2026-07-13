package main

import (
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func mustCreate(t *testing.T, s *Store, title string, dur int, date, seg string) int64 {
	t.Helper()
	id, err := s.CreateTask(title, dur, date, seg)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mustAdvance(t *testing.T, s *Store, today string) {
	t.Helper()
	if err := s.AdvanceToToday(today); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, s *Store, id int64) Task {
	t.Helper()
	task, err := s.taskByID(id)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func TestRolloverMovesTaskForwardWithOneCount(t *testing.T) {
	s := newTestStore(t)
	id := mustCreate(t, s, "sharpen chisels", 30, "2026-07-12", "afternoon")

	mustAdvance(t, s, "2026-07-13")

	task := get(t, s, id)
	if task.PlanDate != "2026-07-13" || task.State != "planned" {
		t.Fatalf("want planned on 2026-07-13, got %s on %q", task.State, task.PlanDate)
	}
	if task.RollCount != 1 {
		t.Fatalf("roll_count = %d, want 1", task.RollCount)
	}
	if task.Segment != "afternoon" {
		t.Fatalf("segment changed on roll: %q", task.Segment)
	}
}

// The G5 acceptance shape: incomplete on days 1-3 with zero action, absent
// from day 4's daily view, present in the pile.
func TestThreeRollDecay(t *testing.T) {
	s := newTestStore(t)
	id := mustCreate(t, s, "clean gutters", 60, "2026-07-10", "morning")

	for i, day := range []string{"2026-07-11", "2026-07-12"} {
		mustAdvance(t, s, day)
		task := get(t, s, id)
		if task.State != "planned" || task.PlanDate != day {
			t.Fatalf("day %s: want planned today, got %s on %q", day, task.State, task.PlanDate)
		}
		if task.RollCount != i+1 {
			t.Fatalf("day %s: roll_count = %d, want %d", day, task.RollCount, i+1)
		}
	}

	mustAdvance(t, s, "2026-07-13")
	task := get(t, s, id)
	if task.State != "pile" {
		t.Fatalf("after third roll: state = %q, want pile", task.State)
	}
	if task.PlanDate != "" || task.Segment != "" {
		t.Fatalf("pile task still holds a day: date %q segment %q", task.PlanDate, task.Segment)
	}
	day, err := s.TasksForDay("2026-07-13")
	if err != nil {
		t.Fatal(err)
	}
	for seg, tasks := range day {
		if len(tasks) != 0 {
			t.Fatalf("day view %s still lists %d task(s)", seg, len(tasks))
		}
	}
}

// A week of silence is absorbed in one pass: each skipped day counts as one
// roll, so old tasks land in the pile and fresh ones surface on today (G7).
func TestMultiDayCatchUp(t *testing.T) {
	s := newTestStore(t)
	old := mustCreate(t, s, "sort garage bolts", 15, "2026-07-06", "morning")
	fresh := mustCreate(t, s, "book dentist", 15, "2026-07-11", "morning")

	mustAdvance(t, s, "2026-07-13")

	if task := get(t, s, old); task.State != "pile" {
		t.Fatalf("7-day-old task: state = %q, want pile", task.State)
	}
	task := get(t, s, fresh)
	if task.State != "planned" || task.PlanDate != "2026-07-13" {
		t.Fatalf("2-day-old task: want planned today, got %s on %q", task.State, task.PlanDate)
	}
	if task.RollCount != 2 {
		t.Fatalf("2-day-old task: roll_count = %d, want 2", task.RollCount)
	}
}

// Deliberate rescheduling is a choice, not neglect: a manual defer never
// touches roll_count; only automatic day-boundary rolls do.
func TestManualDeferDoesNotCountTowardDecay(t *testing.T) {
	s := newTestStore(t)
	id := mustCreate(t, s, "call plumber", 15, "2026-07-13", "morning")

	if err := s.Defer(id, "2026-07-14"); err != nil {
		t.Fatal(err)
	}
	task := get(t, s, id)
	if task.PlanDate != "2026-07-14" || task.RollCount != 0 {
		t.Fatalf("after defer: date %q roll_count %d, want 2026-07-14 and 0", task.PlanDate, task.RollCount)
	}

	mustAdvance(t, s, "2026-07-14") // its own day: no roll
	if task := get(t, s, id); task.RollCount != 0 {
		t.Fatalf("advance onto its own day rolled it: count %d", task.RollCount)
	}

	mustAdvance(t, s, "2026-07-15") // now a real boundary passes
	if task := get(t, s, id); task.RollCount != 1 {
		t.Fatalf("automatic roll after defer: count %d, want 1", task.RollCount)
	}
}

func TestAdvanceIsIdempotentWithinADay(t *testing.T) {
	s := newTestStore(t)
	id := mustCreate(t, s, "water plants", 15, "2026-07-12", "evening")

	mustAdvance(t, s, "2026-07-13")
	mustAdvance(t, s, "2026-07-13")
	mustAdvance(t, s, "2026-07-13")

	if task := get(t, s, id); task.RollCount != 1 {
		t.Fatalf("same-day re-opens rolled the task: count %d, want 1", task.RollCount)
	}
}

func TestDoneAndKilledTasksNeverRoll(t *testing.T) {
	s := newTestStore(t)
	done := mustCreate(t, s, "mow lawn", 60, "2026-07-12", "morning")
	killed := mustCreate(t, s, "alphabetize spice rack", 30, "2026-07-12", "evening")
	if err := s.MarkDone(done); err != nil {
		t.Fatal(err)
	}
	if err := s.Kill(killed); err != nil {
		t.Fatal(err)
	}

	mustAdvance(t, s, "2026-07-13")

	d, k := get(t, s, done), get(t, s, killed)
	if d.State != "done" || d.PlanDate != "2026-07-12" || d.RollCount != 0 {
		t.Fatalf("done task moved: %+v", d)
	}
	if k.State != "killed" || k.PlanDate != "2026-07-12" || k.RollCount != 0 {
		t.Fatalf("killed task moved: %+v", k)
	}
	day, err := s.TasksForDay("2026-07-13")
	if err != nil {
		t.Fatal(err)
	}
	for seg, tasks := range day {
		if len(tasks) != 0 {
			t.Fatalf("closed tasks appeared on today (%s): %+v", seg, tasks)
		}
	}
}

func TestCaptureAppendsWithinSegment(t *testing.T) {
	s := newTestStore(t)
	a := mustCreate(t, s, "first", 15, "2026-07-13", "morning")
	b := mustCreate(t, s, "second", 15, "2026-07-13", "morning")

	day, err := s.TasksForDay("2026-07-13")
	if err != nil {
		t.Fatal(err)
	}
	morning := day["morning"]
	if len(morning) != 2 || morning[0].ID != a || morning[1].ID != b {
		t.Fatalf("capture order not preserved: %+v", morning)
	}
}

// Rolled tasks join today's draft after what today already holds, keeping the
// committed order stable.
func TestRolledTasksAppendAfterTodays(t *testing.T) {
	s := newTestStore(t)
	yesterday := mustCreate(t, s, "from yesterday", 15, "2026-07-12", "morning")
	today := mustCreate(t, s, "already today", 15, "2026-07-13", "morning")

	mustAdvance(t, s, "2026-07-13")

	day, err := s.TasksForDay("2026-07-13")
	if err != nil {
		t.Fatal(err)
	}
	morning := day["morning"]
	if len(morning) != 2 || morning[0].ID != today || morning[1].ID != yesterday {
		t.Fatalf("rolled task did not append after today's: %+v", morning)
	}
}

// The four chips are the only duration currency, enforced by the schema.
func TestSchemaRejectsNonChipDurations(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.CreateTask("free-form", 45, "2026-07-13", "morning"); err == nil {
		t.Fatal("45-minute duration accepted; chips are 15/30/60/120 only")
	}
	if _, err := s.db.Exec(
		`INSERT INTO task (title, duration_min, plan_date, segment) VALUES ('sneaky', 45, '2026-07-13', 'morning')`,
	); err == nil {
		t.Fatal("schema CHECK let a non-chip duration through")
	}
}
