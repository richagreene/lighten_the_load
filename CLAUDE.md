# CLAUDE.md — Lighten the Load

## Standing instruction for every session

Read `planning-app-goals2.md` AND `planning-app-amendment-1-protocol-layer.md`
(both at repo root) before doing anything else — at minimum Part 2 of the goals
document plus the full amendment — and treat the two together as **veto law**.
Amendment 1 (ratified 2026-07-13) adds failure mode F6, goals G8–G9, amends
Anti-Goals 3–4, and expands the closed V1 scope from 10 to 14 items. Resolve
design questions by finding the governing goal (G1–G9), never by asking what
similar apps do. If a proposed feature resembles a feature-veto
example or serves an anti-goal, reject it without discussion. If the user casually
requests something outside the closed V1 list, point back to the goals document and
ask whether he wants to formally amend it — do not build it in the meantime.

## Prime Directive (verbatim)

**Lighten the carrying of a full life.**

A full life — career, home, body, craft, play — generates a constant background
load: the remembering, the arranging, the arithmetic of what fits into a day. This
app exists to shoulder that load so the person's finite attention is spent on
*living* rather than on administering living. And it must never, in exchange, cost
more than it carries, demand more than it gives, or leave its user feeling smaller
than he was before he opened it.

## The Three Commitments (verbatim — the lens for every decision, in this order)

1. **First, do no harm.** The app must never be a source of shame, urgency, or
   debt. No interaction may leave the user feeling behind, judged, or obligated to
   the app itself. A planning tool that makes its user feel bad about his life has
   become a cost of that life — the opposite of its purpose. *(This commitment
   governs G4, G5, G7 and Anti-Goals 3–4.)*
2. **Serve before being summoned.** The highest form of help is work already done:
   the day already drafted, the stale tasks already retired, the arithmetic already
   run. The app earns its place by having quietly set the table, never by calling
   the user to it. *(This commitment governs G1, G7 and the Step-3 proactivity
   rules.)*
3. **Return more than it takes.** Every minute and every tap the app costs must buy
   back more than a minute of order, clarity, or calm. The moment that exchange
   goes negative anywhere in the design, the design is wrong — remove, don't add.
   *(This commitment governs G2, G3, G6 and the 6-minute ceiling.)*

The order is load-bearing: a faster interaction (3) that interrupts the user (2) or
shames him (1) loses to a slower one that doesn't. These are the tiebreaker of last
resort for every design question no specific goal resolves.

**The instrument is not a target.** Success evidence is voluntary three-touch use
5+ days/week in month six under the 6-minute median — never build anything whose
purpose is to move that number. No re-engagement hooks, no mechanics that
manufacture opens. Session-time instrumentation observes honestly, nothing more.

## Hard numbers (law — a design that violates one is wrong, not the constraint)

- Morning confirm: committed plan in ≤ 3 min and ≤ 10 interactions from an
  auto-drafted day. A blank planning screen is a bug. (G1)
- Median total daily time-in-app ≤ 6 min. Surfaces that invite lingering are
  vetoed by construction. (G2)
- Every mid-day change (defer / shrink / kill / reorder) ≤ 2 taps from the day
  view, zero confirmation dialogs, zero cascade edits. (G3)
- Durations come from four one-tap chips only — 15 / 30 / 60 / 120 min. No
  free-form duration entry anywhere.
- Over-budget days show an unmissable capacity state on the commit screen, before
  commit, without scrolling. (G4)
- Tasks roll forward automatically with zero user action; after 3 automatic rolls
  they demote to the weekly pile. The daily view contains no overdue badges,
  counts, or red states, ever. (G5)
- Capture = text + one chip tap, ≤ 10 s, from anywhere in the app. Domain label is
  optional single-tap at most; no other required field exists. (G6)
- After up to 7 skipped days, one action reaches a committed current plan. Zero
  accumulated dialogs, prompts, or triage lists. (G7)
- Tasks live in coarse segments (morning / afternoon / evening), ordered but never
  clocked. No per-task start/end times exist in the data model.
- Notification ceiling (Amendment 1): 1 optional identical morning push + a hard
  maximum of 3 protocol cues per day. Every cue: identical in form, one sentence,
  silent-capable, one-tap dismissed, about a line — never a task, never a count,
  never a judgment. Permanent; not subject to the 60-Day Gate.
- Exactly one metric is recorded about the user: foreground session time (for
  G2's acceptance test). Stored and inspectable; no dashboard, charts, or in-app
  analytics surface.
- Exactly one protocol line is active at any moment (G8); the ladder is fixed and
  dependency-ordered; advancement is calendar-based (14-day window) plus one
  affirmation at the morning confirm on day 15+ — Holding / Give it more time,
  extendable without limit, penalty, or comment. No skipping, no parallel lines,
  no surface that shows the whole ladder; future lines are invisible.
- The app never records whether a line was kept (G9): no per-day per-line
  completion field may exist in the schema, ever. Cues generate zero state.
  Established lines that occupy time appear only as recurring blocks in the
  draft (V1 item 14 = item 5 machinery), with no checkbox, no sweep, no state.

## Anti-goals (permanent vetoes, never deferrals)

1. **Not a time tracker** — no timers, actuals, or planned-vs-actual, ever.
2. **Not a project management system** — no hierarchies, subtasks, dependencies,
   milestones, Gantt.
3. **Not a habit *scoring* engine** (amended by Amendment 1) — the app introduces
   behaviors; it never grades them. No streaks, points, badges, celebrations,
   adherence percentages, or check histories. Ladder advancement is calendar plus
   the single Holding / Give-it-more-time question, nothing else.
4. **Not a notification engine** (amended by Amendment 1) — hard ceiling of one
   optional morning push + 3 one-sentence protocol cues per day, forever.
5. **Not a second brain** — no notes, documents, links, or reference storage.
6. **Not a system of record for the calendar** — import read-only; never create or
   edit calendar events.

## Closed V1 scope (nothing else ships; sole expansion path = 60-Day Adherence Gate)

1. Task capture: text + one duration chip (15/30/60/120), optional single-tap
   domain label
2. Auto-drafted daily plan for today and tomorrow: ordered tasks in coarse
   segments, no clock times
3. Read-only calendar import for fixed commitments
4. Per-day capacity meter with unmissable over-budget state at commit
5. Recurring blocks that auto-place into drafts
6. Evening sweep: one-tap done / roll / kill per item
7. Auto-rollover with 3-roll decay into a weekly pile, plus the weekly pile view
8. One-tap cold restart ("rebuild today")
9. One optional daily push notification ("your plan is ready")
10. Session-time instrumentation (the sole metric, for G2)
11. Protocol ladder (Amendment 1) — fixed ordered list; exactly one active line;
    established + active visible only, future lines invisible
12. Guardrail cues (Amendment 1) — time-anchored, ≤ 3/day total, one sentence,
    one-tap dismiss, zero state written
13. Line advancement (Amendment 1) — day 15+: one question appended to the
    morning confirm (Holding / Give it more time); no other prompt, ever
14. Established time-occupying lines auto-place into drafts as recurring blocks —
    reusing item 5, not new machinery — and consume capacity in the G4 meter

## Copy rules (Commitment 1 governs all UI text)

Banned vocabulary anywhere in the interface: "overdue," "missed," "failed,"
"behind," "you haven't," "don't forget," "still pending," streak language, any
urgency framing. Rolled tasks are simply *on today's draft*; decayed tasks are *in
the weekly pile* — never "given up on." Red as a semantic color for user state is
banned app-wide. No count of undone work ever appears on the day view — including
the weekly-pile surfacing row and footer link, which are count-free (a numeral of
undone work is the badge-count shape G5 bans, whatever the label). The over-budget
meter speaks like a fuel gauge: `Planned 9h · 7h fits today` — arithmetic, not
judgment. Commit is never blocked.

## Stack verdict (committed)

Go (stdlib `net/http` + `html/template`), SQLite in one file via `modernc.org/sqlite`,
server-rendered HTML + minimal vanilla JS, used from the phone as a home-screen PWA,
self-hosted as a single static binary with an in-process nightly scheduler, reached
over the user's Tailscale overlay network via `tailscale serve` (trusted HTTPS
auto-provisioned — service workers and Web Push require a secure context — reachable
anywhere, no public exposure, no cert maintenance; any WireGuard-based equivalent
works identically). One command to run. Calendar import = ICS subscription URL,
fetched nightly, read-only. Daily notification = Web Push with self-generated VAPID
keys from the same binary (iOS requires home-screen install; if delivery proves
unreliable, the notification-channel fallback is a self-hosted ntfy topic — not a
stack revisit).

**One condition for revisiting:** if the G1 five-real-mornings test shows the
home-screen PWA cannot deliver the daily loop itself (cold-open latency or
interaction lag blowing the 3-minute budget), swap the client layer for a thin
native shell — server, data model, and views stay.

Dependency ledger (one sentence each, per build rules):
- `modernc.org/sqlite` — pure-Go SQLite driver; keeps the single-binary, no-cgo run
  model.
- `github.com/SherClockHolmes/webpush-go` — VAPID/Web Push encryption is
  cryptographic plumbing that should not be hand-rolled.
- ICS parsing: stdlib-only (~100 lines for SUMMARY/DTSTART/DTEND + simple weekly
  RRULE); admit a parser dependency only if real feeds break it.

## Data model (v1, complete — every field traces to a V1 scope item)

- `task(id AUTOINCREMENT, title, duration_min CHECK IN (15,30,60,120), domain NULL,
  state CHECK IN ('planned','pile','done','killed'), plan_date NULL, segment
  CHECK IN ('morning','afternoon','evening') NULL, position, roll_count DEFAULT 0)`
  — no priority, no due date, no clock times, no parent id, no notes, no actuals,
  no timestamps (history is not on the V1 list; the pile view orders by id).
  Manual defers do NOT increment roll_count; only automatic day-boundary rolls do.
- `day(date PK, committed_at NULL)` — drafts are assembled at render time; nothing
  stored to cascade-edit.
- `recurring_block(id, title, duration_min <same chips>, segment, weekdays)` —
  merged into drafts at assembly, never materialized as tasks; cannot roll, decay,
  or be swept.
- `calendar_event(id, ics_uid, date, start_time, end_time, title, all_day)` —
  replaceable read-only cache; clock times live here, never on tasks.
- `push_subscription(id, endpoint, p256dh, auth)`
- `session(id, date, started_at, last_seen_at)` — the sole user metric; heartbeat
  while visible; inspectable via SQL/plain-text endpoint only.
- `setting(key, value)` — closed key set: `ics_url`, `day_start`, `day_end`,
  `notify_enabled`, `notify_time`, `domains`, `protocol_line`, `protocol_since`.
- The protocol layer has NO table: its entire persistent state is the two
  settings above (active line number 1–11 or 12=done, window-start date). The
  ladder itself — line texts, cue sentences and anchors, block specs for
  stillness/deep work/train — lives in code (`protocol.go`). Established lines'
  only other footprint is ordinary `recurring_block` rows materialized once at
  establishment. Nothing per-day, per-line can be written anywhere (G9), and
  `TestG9SchemaHoldsNoComplianceRecord` locks the schema's table set so a
  compliance record cannot appear without failing the suite.

Capacity arithmetic: available = (day_end − day_start) − Σ calendar events in the
waking window; planned = Σ task chips + Σ recurring-block chips that day.

## Milestone plan and status

- [x] **M1 — Walking skeleton** (done 2026-07-13): capture (text+chip, chip-tap
  saves) → today view with segments → one-tap ✓/→/✕ sweep → automatic rollover +
  3-roll decay + catch-up pass on open. → G6 acceptance; G5 mechanics; G3 partial.
  Verified: 10 loop-logic tests green (`go test ./...` — rollover, G5 3-day decay
  shape, 7-day catch-up, defer-doesn't-count, same-day idempotence, day-boundary,
  schema chip CHECK); capture/done/defer/kill exercised end-to-end over HTTP;
  catch-up confirmed firing on GET /; rendered UI greps clean for banned
  vocabulary and red. Capture form audit: text + one chip, no other field.
  Decisions: zero JS so far; done tasks stay visible (struck through) until their
  day ends; captures land in the current segment by time-of-day heuristic (a
  capture default only — segments stay unclocked).
- [x] **M2 — Capacity, commit, tomorrow** (done 2026-07-13): commit flow, capacity
  meter + over-budget state, waking-hours setting, tomorrow page, shrink strip,
  reorder, domain chips. → G4 acceptance (+inverse); G3 full; G6 full.
  Verified: 19 tests green, including the G4 fixture as code (10h chips vs 8h →
  `Planned 10h · 8h fits today`, hatched ochre bar; inverse `… free`) and the same
  states exercised live over HTTP on the commit screen (meter sticky at top,
  adjacent to Commit — visible without scrolling; Commit never blocked). G3
  enumeration from day view: defer 1 tap (→), kill 1 tap (✕), shrink 2 taps
  (title→chip), reorder 2 taps (title→↑/↓); zero dialogs, zero cascades. G6:
  domain = optional single-tap radio chips from `domains` setting; capture form
  still requires text + one chip only. Copy audit clean on all three pages.
  Decisions: still zero JS — the shrink/segment/reorder strip is a <details>
  expander; re-commit is a quiet no-op keeping the first stamp; done tasks still
  count toward planned (they were part of the day); capture from the tomorrow
  page lands on tomorrow's morning; → always means "one day past the task's own
  date". Settings enforce the closed key set (unknown keys error).
*(Amendment 1, ratified 2026-07-13, re-sequenced everything below M2: M3 =
protocol layer on the item-5 recurring-block substrate; calendar/ICS → M4;
pile + cold restart → M5; notification/instrumentation/audits → M6 with the
audit gates extended to G8/G9 and cue push under the amended ceiling.)*

- [x] **M3 — Protocol layer + recurring blocks** (done 2026-07-13, plan approved
  by owner): item-5 substrate (recurring_block table per data model, merged into
  drafts at render, counted by the G4 meter, managed on settings) + items 11–14
  (ladder in code, two-setting state, day-15+ affirmation, cues, block
  materialization at establishment). → G8 acceptance; G9 acceptance; item 14
  join; G4 with blocks.
  Verified: 30 tests green — ladder day-arithmetic (no question ≤ day 14, due
  day 15+, Holding advances exactly one line, extension reopens window, stale/
  early answers no-op), cue cap-of-3 with recency priority and windowing, chip
  law on line blocks, one-time materialization (stillness → 30m morning block),
  weekday recurrence, and the executable G9 schema lock. Live over HTTP: ladder
  auto-started at line 1; question appeared at day 16 beside the confirm;
  more-time/holding/double-tap all behaved; stillness block landed in the draft
  and meter; cue rendered inside its window with checkbox dismiss (no request,
  no route, no state); future lines absent from every page; copy and red audits
  clean; blocks render with zero buttons.
  Decisions (approved): protocol state = two settings only; chip mappings
  stillness→30m/deep work→120m (over-reserve protects it)/train→60m MWF,
  editable as ordinary blocks after establishment; "Give it more time" restarts
  the full 14-day window; line 1 activated on first run with day_start as the
  wake anchor; cue eligibility = active line first then most recently
  established, ≤ 3/day; cue push delivery lands in M6 under the amended
  ceiling.
- [x] **M4 (was M3) — Calendar import** (done 2026-07-13): stdlib ICS parser
  (folding, escapes, DATE/UTC/TZID-as-local forms, DAILY/WEEKLY RRULE with
  BYDAY/INTERVAL/UNTIL), replaceable calendar_event cache expanded 14 days out,
  events rendered read-only in segments by start hour with all-day rows under
  the header, timed events subtract their waking-window overlap from available
  capacity (all-day subtract nothing), in-process scheduler (fetch at startup +
  ~daily) plus immediate fetch on ics_url save, `N events cached` note on
  settings. → G1 (draft = calendar + blocks + rolled; 5-mornings protocol
  handed to owner); G4 with real commitments.
  Verified: 36 tests green (parser shapes, weekly/daily expansion incl. UNTIL
  and INTERVAL, window clamping, cache replacement without dupes); live over
  HTTP against a local ICS server — 9 occurrences cached on settings save,
  events in the right segments with clock times, meter honest (15h − 1h45m of
  events = 13h 15m; 10h of chips then read `3h 15m free`), zero calendar write
  routes (anti-goal 6), events render with no buttons, copy audit clean. The
  G9 schema lock fired on the new table and calendar_event was admitted
  deliberately (commitments, no line reference, no completion state).
  Decisions: TZID times treated as server-local (server lives where the user
  does); fetch errors leave the previous cache standing and never surface in
  the daily loop; clearing ics_url empties the cache; midnight-crossing events
  consume through day_end.
- [ ] **M4 — Pile + cold restart**: weekly pile view, once-weekly surfacing row +
  footer link (both count-free), 7-day-gap fixture proving one-action restart.
  → G5 full (+UI grep); G7.
- [ ] **M5 — Notification, instrumentation, audits**: PWA manifest + service
  worker, Web Push, session heartbeat + plain-text endpoint, automated
  banned-vocabulary/red-state/overdue-element audits plus a zero-counts-of-undone-
  work check on the day view, scripted G1–G7 checklist, real-morning protocol doc.
  → G2 instrumentation; V1 items 9–10; audit gates.

Vertical slices only; every session ends with the app runnable (`go run .`); no
speculative abstraction; automated tests cover loop logic (rollover/decay, capacity
arithmetic, day boundaries, draft assembly, 7-day restart) — not UI trivia.

Update this file as milestones complete — it is how decisions survive sessions.
