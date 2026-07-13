package main

import (
	"database/sql"
	"fmt"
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
`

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
func (s *Store) CreateTask(title string, durationMin int, planDate, segment string) (int64, error) {
	if title == "" {
		return 0, fmt.Errorf("empty title")
	}
	if !validDuration(durationMin) {
		return 0, fmt.Errorf("duration %d is not one of the four chips", durationMin)
	}
	if !validSegment(segment) {
		return 0, fmt.Errorf("unknown segment %q", segment)
	}
	res, err := s.db.Exec(`
		INSERT INTO task (title, duration_min, state, plan_date, segment, position)
		VALUES (?, ?, 'planned', ?, ?,
			(SELECT COALESCE(MAX(position), 0) + 1 FROM task WHERE plan_date = ? AND segment = ?))`,
		title, durationMin, planDate, segment, planDate, segment)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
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
