package main

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

const dateLayout = "2006-01-02"

// Segments are ordered buckets, never clocked (G3 veto).
var segments = []string{"morning", "afternoon", "evening"}

const schema = `
CREATE TABLE IF NOT EXISTS task (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	title        TEXT    NOT NULL,
	duration_min INTEGER NOT NULL CHECK (duration_min IN (15, 30, 60, 120)),
	domain       TEXT,
	state        TEXT    NOT NULL DEFAULT 'planned'
	             CHECK (state IN ('planned', 'pile', 'done', 'killed')),
	plan_date    TEXT,
	segment      TEXT    CHECK (segment IN ('morning', 'afternoon', 'evening')),
	position     INTEGER NOT NULL DEFAULT 0,
	roll_count   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS day (
	date         TEXT PRIMARY KEY,
	committed_at TEXT
);

CREATE TABLE IF NOT EXISTS setting (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

/* A replaceable read-only cache of the ICS feed. Clock times live here and
   only here — never on tasks (G3). There is no write path back to the
   calendar (anti-goal 6). */
CREATE TABLE IF NOT EXISTS calendar_event (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	ics_uid    TEXT NOT NULL,
	date       TEXT NOT NULL,
	start_time TEXT NOT NULL DEFAULT '',
	end_time   TEXT NOT NULL DEFAULT '',
	title      TEXT NOT NULL,
	all_day    INTEGER NOT NULL DEFAULT 0
);

/* Blocks merge into drafts at assembly and are never materialized as tasks:
   no state, no plan_date, no roll_count — nothing per-day exists to record,
   which is the structural half of G9. */
CREATE TABLE IF NOT EXISTS recurring_block (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	title        TEXT    NOT NULL,
	duration_min INTEGER NOT NULL CHECK (duration_min IN (15, 30, 60, 120)),
	segment      TEXT    NOT NULL CHECK (segment IN ('morning', 'afternoon', 'evening')),
	weekdays     INTEGER NOT NULL
);
`

// settingDefaults is the closed key set (CLAUDE.md data model); keys outside
// it do not exist. protocol_line/protocol_since are the protocol layer's
// entire persistent state (Amendment 1, item 11).
var settingDefaults = map[string]string{
	"ics_url":        "",
	"day_start":      "07:00",
	"day_end":        "22:00",
	"notify_enabled": "",
	"notify_time":    "",
	"domains":        "",
	"protocol_line":  "1",
	"protocol_since": "",
}

type Task struct {
	ID          int64
	Title       string
	DurationMin int
	Domain      string
	State       string
	PlanDate    string
	Segment     string
	Position    int
	RollCount   int
}

type Store struct {
	db *sql.DB
}

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// The app is single-user; one connection sidesteps SQLITE_BUSY entirely.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func validDuration(min int) bool {
	return min == 15 || min == 30 || min == 60 || min == 120
}

func validSegment(seg string) bool {
	return seg == "morning" || seg == "afternoon" || seg == "evening"
}

// CreateTask puts a captured task at the end of a segment on the given day.
// domain is the optional single-tap label; empty means none.
func (s *Store) CreateTask(title string, durationMin int, planDate, segment, domain string) (int64, error) {
	if title == "" {
		return 0, fmt.Errorf("empty title")
	}
	if !validDuration(durationMin) {
		return 0, fmt.Errorf("duration %d is not one of the four chips", durationMin)
	}
	if !validSegment(segment) {
		return 0, fmt.Errorf("unknown segment %q", segment)
	}
	var dom any
	if domain != "" {
		dom = domain
	}
	res, err := s.db.Exec(`
		INSERT INTO task (title, duration_min, domain, state, plan_date, segment, position)
		VALUES (?, ?, ?, 'planned', ?, ?,
			(SELECT COALESCE(MAX(position), 0) + 1 FROM task WHERE plan_date = ? AND segment = ?))`,
		title, durationMin, dom, planDate, segment, planDate, segment)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Setting returns a value from the closed key set, falling back to the
// default when unset.
func (s *Store) Setting(key string) (string, error) {
	def, ok := settingDefaults[key]
	if !ok {
		return "", fmt.Errorf("unknown setting %q", key)
	}
	var v string
	err := s.db.QueryRow(`SELECT value FROM setting WHERE key = ?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return def, nil
	}
	if err != nil {
		return "", err
	}
	return v, nil
}

func (s *Store) SetSetting(key, value string) error {
	if _, ok := settingDefaults[key]; !ok {
		return fmt.Errorf("unknown setting %q", key)
	}
	_, err := s.db.Exec(`
		INSERT INTO setting (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// CommitDay stamps the morning confirm. Re-committing is a quiet no-op:
// the first stamp stands, and nothing is ever asked twice.
func (s *Store) CommitDay(date, at string) error {
	_, err := s.db.Exec(`
		INSERT INTO day (date, committed_at) VALUES (?, ?)
		ON CONFLICT (date) DO UPDATE SET committed_at = COALESCE(day.committed_at, excluded.committed_at)`,
		date, at)
	return err
}

func (s *Store) IsCommitted(date string) (bool, error) {
	var at sql.NullString
	err := s.db.QueryRow(`SELECT committed_at FROM day WHERE date = ?`, date).Scan(&at)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return at.Valid, nil
}

// PlannedMinutes sums the day's chips. Done tasks still count — they were
// part of the day's plan; killed tasks are gone.
func (s *Store) PlannedMinutes(date string) (int, error) {
	var min int
	err := s.db.QueryRow(`
		SELECT COALESCE(SUM(duration_min), 0) FROM task
		WHERE plan_date = ? AND state IN ('planned', 'done')`, date).Scan(&min)
	return min, err
}

// SetDuration shrinks (or grows) a task to another chip.
func (s *Store) SetDuration(id int64, durationMin int) error {
	if !validDuration(durationMin) {
		return fmt.Errorf("duration %d is not one of the four chips", durationMin)
	}
	_, err := s.db.Exec(`UPDATE task SET duration_min = ? WHERE id = ? AND state = 'planned'`, durationMin, id)
	return err
}

// SetSegment moves a task to the end of another segment on its own day.
func (s *Store) SetSegment(id int64, segment string) error {
	if !validSegment(segment) {
		return fmt.Errorf("unknown segment %q", segment)
	}
	_, err := s.db.Exec(`
		UPDATE task SET segment = ?, position =
			(SELECT COALESCE(MAX(position), 0) + 1 FROM task t2
			 WHERE t2.plan_date = task.plan_date AND t2.segment = ? AND t2.id != task.id)
		WHERE id = ? AND state = 'planned'`, segment, segment, id)
	return err
}

// Move swaps a task with its neighbor above or below in the same segment.
// At the edge it is a quiet no-op.
func (s *Store) Move(id int64, up bool) error {
	t, err := s.taskByID(id)
	if err != nil {
		return err
	}
	if t.State != "planned" {
		return nil
	}
	op, ord := ">", "ASC"
	if up {
		op, ord = "<", "DESC"
	}
	var nID int64
	var nPos int
	err = s.db.QueryRow(fmt.Sprintf(`
		SELECT id, position FROM task
		WHERE plan_date = ? AND segment = ? AND state = 'planned' AND (position %s ? OR (position = ? AND id %s ?))
		ORDER BY position %s, id %s LIMIT 1`, op, op, ord, ord),
		t.PlanDate, t.Segment, t.Position, t.Position, t.ID).Scan(&nID, &nPos)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Positions can collide after rolls; renumbering both rows keeps the swap
	// stable even then.
	if nPos == t.Position {
		if up {
			nPos--
		} else {
			nPos++
		}
	}
	if _, err := tx.Exec(`UPDATE task SET position = ? WHERE id = ?`, nPos, t.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE task SET position = ? WHERE id = ?`, t.Position, nID); err != nil {
		return err
	}
	return tx.Commit()
}

// DeferNext moves a task one day past its own plan date — the → action,
// wherever the task currently sits.
func (s *Store) DeferNext(id int64) error {
	t, err := s.taskByID(id)
	if err != nil {
		return err
	}
	if t.State != "planned" || t.PlanDate == "" {
		return nil
	}
	d, err := time.Parse(dateLayout, t.PlanDate)
	if err != nil {
		return err
	}
	return s.Defer(id, d.AddDate(0, 0, 1).Format(dateLayout))
}

func (s *Store) MarkDone(id int64) error {
	_, err := s.db.Exec(`UPDATE task SET state = 'done' WHERE id = ? AND state = 'planned'`, id)
	return err
}

func (s *Store) Kill(id int64) error {
	_, err := s.db.Exec(`UPDATE task SET state = 'killed' WHERE id = ? AND state = 'planned'`, id)
	return err
}

// Defer moves a task to another day by the user's choice. Deliberate
// rescheduling is not neglect: roll_count is untouched (Commitment 1).
func (s *Store) Defer(id int64, toDate string) error {
	_, err := s.db.Exec(`
		UPDATE task SET plan_date = ?, position =
			(SELECT COALESCE(MAX(position), 0) + 1 FROM task t2
			 WHERE t2.plan_date = ? AND t2.segment = task.segment)
		WHERE id = ? AND state = 'planned'`,
		toDate, toDate, id)
	return err
}

// TasksForDay returns planned and done tasks for one day, in segment order.
// Done tasks stay visible on their day (they vanish with the day itself);
// killed tasks are gone immediately.
func (s *Store) TasksForDay(date string) (map[string][]Task, error) {
	rows, err := s.db.Query(`
		SELECT id, title, duration_min, COALESCE(domain, ''), state,
		       COALESCE(plan_date, ''), COALESCE(segment, ''), position, roll_count
		FROM task
		WHERE plan_date = ? AND state IN ('planned', 'done')
		ORDER BY segment, position, id`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byQuery := map[string][]Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.DurationMin, &t.Domain, &t.State,
			&t.PlanDate, &t.Segment, &t.Position, &t.RollCount); err != nil {
			return nil, err
		}
		byQuery[t.Segment] = append(byQuery[t.Segment], t)
	}
	return byQuery, rows.Err()
}

// AdvanceToToday is the catch-up pass: every planned task left on a past day
// rolls forward one count per elapsed day boundary, with zero user action.
// A task whose count reaches three demotes to the weekly pile instead of
// appearing on today's draft (G5). Running it twice on the same day is a
// no-op, and any number of skipped days is absorbed in this single pass (G7).
func (s *Store) AdvanceToToday(today string) error {
	todayT, err := time.Parse(dateLayout, today)
	if err != nil {
		return fmt.Errorf("bad date %q: %w", today, err)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
		SELECT id, plan_date, segment, roll_count FROM task
		WHERE state = 'planned' AND plan_date < ?
		ORDER BY plan_date, segment, position, id`, today)
	if err != nil {
		return err
	}
	type stale struct {
		id        int64
		planDate  string
		segment   string
		rollCount int
	}
	var stales []stale
	for rows.Next() {
		var st stale
		if err := rows.Scan(&st.id, &st.planDate, &st.segment, &st.rollCount); err != nil {
			rows.Close()
			return err
		}
		stales = append(stales, st)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, st := range stales {
		planT, err := time.Parse(dateLayout, st.planDate)
		if err != nil {
			return fmt.Errorf("task %d has bad plan_date %q: %w", st.id, st.planDate, err)
		}
		elapsed := int(todayT.Sub(planT).Hours() / 24)
		newCount := st.rollCount + elapsed
		if newCount >= 3 {
			_, err = tx.Exec(`
				UPDATE task SET state = 'pile', plan_date = NULL, segment = NULL,
					position = 0, roll_count = 3
				WHERE id = ?`, st.id)
		} else {
			_, err = tx.Exec(`
				UPDATE task SET plan_date = ?, roll_count = ?, position =
					(SELECT COALESCE(MAX(position), 0) + 1 FROM task t2
					 WHERE t2.plan_date = ? AND t2.segment = task.segment AND t2.id != task.id)
				WHERE id = ?`, today, newCount, today, st.id)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Block struct {
	ID          int64
	Title       string
	DurationMin int
	Segment     string
	Weekdays    int
}

func (s *Store) CreateBlock(title string, durationMin int, segment string, weekdays int) (int64, error) {
	if title == "" {
		return 0, fmt.Errorf("empty title")
	}
	if !validDuration(durationMin) {
		return 0, fmt.Errorf("duration %d is not one of the four chips", durationMin)
	}
	if !validSegment(segment) {
		return 0, fmt.Errorf("unknown segment %q", segment)
	}
	if weekdays&weekdaysAll == 0 {
		return 0, fmt.Errorf("block needs at least one weekday")
	}
	res, err := s.db.Exec(`
		INSERT INTO recurring_block (title, duration_min, segment, weekdays)
		VALUES (?, ?, ?, ?)`, title, durationMin, segment, weekdays&weekdaysAll)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteBlock(id int64) error {
	_, err := s.db.Exec(`DELETE FROM recurring_block WHERE id = ?`, id)
	return err
}

func (s *Store) ListBlocks() ([]Block, error) {
	rows, err := s.db.Query(`
		SELECT id, title, duration_min, segment, weekdays
		FROM recurring_block ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Block
	for rows.Next() {
		var b Block
		if err := rows.Scan(&b.ID, &b.Title, &b.DurationMin, &b.Segment, &b.Weekdays); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// BlocksForDay merges blocks into one day's draft at assembly time, grouped
// by segment. Nothing is written: the same block row serves every day it
// recurs on.
func (s *Store) BlocksForDay(date string) (map[string][]Block, error) {
	d, err := time.Parse(dateLayout, date)
	if err != nil {
		return nil, err
	}
	bit := 1 << int(d.Weekday())
	blocks, err := s.ListBlocks()
	if err != nil {
		return nil, err
	}
	out := map[string][]Block{}
	for _, b := range blocks {
		if b.Weekdays&bit != 0 {
			out[b.Segment] = append(out[b.Segment], b)
		}
	}
	return out, nil
}

// BlockMinutes is the day's standing-commitment load for the G4 meter.
func (s *Store) BlockMinutes(date string) (int, error) {
	byseg, err := s.BlocksForDay(date)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, blocks := range byseg {
		for _, b := range blocks {
			total += b.DurationMin
		}
	}
	return total, nil
}

type Event struct {
	ID     int64
	UID    string
	Date   string
	Start  string
	End    string
	Title  string
	AllDay bool
}

// ReplaceEvents swaps the whole calendar cache for a fresh expansion — the
// cache is replaceable by design, never edited in place.
func (s *Store) ReplaceEvents(occs []Occurrence) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM calendar_event`); err != nil {
		return err
	}
	for _, o := range occs {
		if _, err := tx.Exec(`
			INSERT INTO calendar_event (ics_uid, date, start_time, end_time, title, all_day)
			VALUES (?, ?, ?, ?, ?, ?)`,
			o.UID, o.Date, o.Start, o.End, o.Title, o.AllDay); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EventsForDay returns one day's commitments, timed ones in clock order.
func (s *Store) EventsForDay(date string) ([]Event, error) {
	rows, err := s.db.Query(`
		SELECT id, ics_uid, date, start_time, end_time, title, all_day
		FROM calendar_event WHERE date = ?
		ORDER BY all_day DESC, start_time, id`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.UID, &e.Date, &e.Start, &e.End, &e.Title, &e.AllDay); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) EventCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM calendar_event`).Scan(&n)
	return n, err
}

// ProtocolState returns the active line and its window start, opening the
// window on first read (the ladder begins the day the layer ships).
func (s *Store) ProtocolState(today string) (int, string, error) {
	lineStr, err := s.Setting("protocol_line")
	if err != nil {
		return 0, "", err
	}
	line, err := strconv.Atoi(lineStr)
	if err != nil || line < 1 {
		return 0, "", fmt.Errorf("bad protocol_line %q", lineStr)
	}
	since, err := s.Setting("protocol_since")
	if err != nil {
		return 0, "", err
	}
	if since == "" && line <= len(ladder) {
		since = today
		if err := s.SetSetting("protocol_since", since); err != nil {
			return 0, "", err
		}
	}
	return line, since, nil
}

// AnswerLine handles the day-15+ affirmation. answeredLine must match the
// active line, which makes a double-tap (or a stale page) a quiet no-op.
// Holding establishes the line — materializing its block, if it has one, as
// a single ordinary recurring_block row — and opens the next line's window.
// "Give it more time" reopens the window; no penalty, no comment, no record.
func (s *Store) AnswerLine(answeredLine int, holding bool, today string) error {
	active, since, err := s.ProtocolState(today)
	if err != nil {
		return err
	}
	if answeredLine != active || active > len(ladder) || !questionDue(active, since, today) {
		return nil
	}
	if holding {
		if spec := ladder[active-1].block; spec != nil {
			if _, err := s.CreateBlock(spec.title, spec.durationMin, spec.segment, spec.weekdays); err != nil {
				return err
			}
		}
		if err := s.SetSetting("protocol_line", strconv.Itoa(active+1)); err != nil {
			return err
		}
	}
	return s.SetSetting("protocol_since", today)
}

// taskByID is a test helper kept in the main package for the loop-logic tests.
func (s *Store) taskByID(id int64) (Task, error) {
	var t Task
	err := s.db.QueryRow(`
		SELECT id, title, duration_min, COALESCE(domain, ''), state,
		       COALESCE(plan_date, ''), COALESCE(segment, ''), position, roll_count
		FROM task WHERE id = ?`, id).
		Scan(&t.ID, &t.Title, &t.DurationMin, &t.Domain, &t.State,
			&t.PlanDate, &t.Segment, &t.Position, &t.RollCount)
	return t, err
}
