package main

import (
	"fmt"
	"strings"
	"time"
)

// The protocol ladder (Amendment 1). The ladder is fixed and dependency-
// ordered: each line removes a failure cause for the next. It lives in code,
// not in the database — the app knows which line is active and since when
// (two settings), and nothing else. There is nowhere to record how a day
// went, by construction (G9).

// introDays is the introduction window: the affirmation question appears at
// the morning confirm from day introDays+1 of a line's window.
const introDays = 14

// lineDone is the protocol_line value once every line is established.
var lineDone = len(ladder) + 1

// cueWindow anchors a cue to the user's own clock. Both bounds are minutes
// since midnight, derived from the day_start (S) and day_end (E) settings.
type cueWindow func(s, e int) (from, to int)

type blockSpec struct {
	title       string
	durationMin int // one of the four chips — chip law holds for lines too
	segment     string
	weekdays    int // bitmask, bit = time.Weekday (Sunday = bit 0)
}

type protocolLine struct {
	text   string     // the line, shown while active
	cue    string     // one sentence; "" = this line never cues
	window cueWindow  // nil iff cue is ""
	block  *blockSpec // non-nil = establishing this line places a block
}

const (
	weekdaysAll = 0b1111111
	weekdaysMoF = 0b0111110 // Mon-Fri
	weekdaysMWF = 0b0101010 // Mon, Wed, Fri
)

// ladder index 0 is line 1.
var ladder = []protocolLine{
	{
		text:   "Fixed wake. No alarm negotiation, no weekend drift.",
		cue:    "Fixed wake at %s.", // %s = day_start
		window: func(s, e int) (int, int) { return e - 60, e },
	},
	{
		text:   "Protect the sleep: same bedtime, phone charges in another room, no water in the last hour.",
		cue:    "Phone charges in the other room; water is done for tonight.",
		window: func(s, e int) (int, int) { return e - 60, e },
	},
	{
		text:   "No phone for the first hour.",
		cue:    "First hour: no phone.",
		window: func(s, e int) (int, int) { return s, s + 60 },
	},
	{
		text:   "Light, water, movement. Coffee after, not before.",
		cue:    "Light, water, movement — coffee after.",
		window: func(s, e int) (int, int) { return s, s + 60 },
	},
	{
		text:  "Twenty minutes of stillness.",
		block: &blockSpec{title: "Stillness", durationMin: 30, segment: "morning", weekdays: weekdaysAll},
	},
	{
		text:  "Deep work block before anything reactive.",
		block: &blockSpec{title: "Deep work", durationMin: 120, segment: "morning", weekdays: weekdaysMoF},
	},
	{
		text:   "Reactive work, batched — not continuous.",
		cue:    "Reactive work runs in batches, not a stream.",
		window: func(s, e int) (int, int) { m := (s + e) / 2; return m - 30, m + 30 },
	},
	{
		text:   "Hard stop on work. A line where the laptop closes.",
		cue:    "The laptop closes here.",
		window: func(s, e int) (int, int) { return e - 180, e - 120 },
	},
	{
		text:  "Train. Scheduled, non-negotiable, same slots weekly.",
		block: &blockSpec{title: "Train", durationMin: 60, segment: "afternoon", weekdays: weekdaysMWF},
	},
	{
		text:   "Eat the same boring things most days.",
		cue:    "Meals are already decided.",
		window: func(s, e int) (int, int) { m := (s + e) / 2; return m - 30, m + 30 },
	},
	{
		text:   "Evening is analog.",
		cue:    "The evening is analog.",
		window: func(s, e int) (int, int) { return e - 120, e - 60 },
	},
}

// questionDue reports whether the affirmation belongs on today's morning
// confirm: day 15+ of the active line's window. Advancement is calendar plus
// one affirmation — never adherence-measured (G9).
func questionDue(activeLine int, since, today string) bool {
	if activeLine < 1 || activeLine > len(ladder) || since == "" {
		return false
	}
	sinceT, err := time.Parse(dateLayout, since)
	if err != nil {
		return false
	}
	todayT, err := time.Parse(dateLayout, today)
	if err != nil {
		return false
	}
	return int(todayT.Sub(sinceT).Hours()/24) >= introDays
}

type cueView struct {
	Line     int
	Sentence string
}

// cuesFor picks today's cues: the active line first, then the most recently
// established lines, at most three for the whole day (amended Anti-Goal 4),
// each shown only inside its own time window. nowMin/s/e are minutes since
// midnight; dayStart is the "07:00"-style label for cues that state it.
func cuesFor(activeLine, nowMin, s, e int, dayStart string) []cueView {
	var out []cueView
	eligible := 0
	consider := func(n int) {
		if eligible >= 3 || n < 1 || n > len(ladder) {
			return
		}
		l := ladder[n-1]
		if l.cue == "" {
			return
		}
		eligible++
		from, to := l.window(s, e)
		if nowMin >= from && nowMin < to {
			sentence := l.cue
			if strings.Contains(sentence, "%s") {
				sentence = fmt.Sprintf(sentence, dayStart)
			}
			out = append(out, cueView{Line: n, Sentence: sentence})
		}
	}
	if activeLine >= 1 && activeLine <= len(ladder) {
		consider(activeLine)
	}
	top := activeLine - 1
	if activeLine > len(ladder) {
		top = len(ladder)
	}
	for n := top; n >= 1; n-- {
		consider(n)
	}
	return out
}
