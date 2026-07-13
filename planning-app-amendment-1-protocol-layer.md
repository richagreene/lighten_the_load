# Amendment 1 — The Protocol Layer

**Status:** Formal amendment to `planning-app-goals.md`. Ratified by the owner. Supersedes the sections named below. Everything not named here stands unchanged.

**What this changes:** The app was scoped as a *planner* — it lightens the day by drafting it. This amendment adds a second job: the app also **holds the lines** of a daily protocol, introducing them one at a time, in a dependency-ordered ladder, and quietly reminding the user where the line sits.

**Why this is not scope drift:** It is an implementation of Commitment 2 (*Serve before being summoned*). The highest form of help is work already done — including the work of remembering where the line is, so willpower doesn't have to hold it. The Prime Directive is unchanged: **lighten the carrying of a full life.** A protocol held by an app is lighter than a protocol held by discipline.

**Why it is dangerous, and where the guardrails go:** Every habit app in existence solves this by scoring the user, and scoring the user is a direct violation of Commitment 1 (*First, do no harm*). This amendment therefore adds the capability while explicitly banning the mechanism. See G9.

---

## New Failure Mode

**F6 — Protocol collapse by simultaneous adoption.** The user reads a description of a good day and tries to become it on Monday. Fourteen new behaviors adopted at once fail as a set by Friday, and the failure is attributed not to the method but to the self. The person concludes he is the problem, and the *next* attempt starts from a lower floor than the first. An ideal day is a destination, not a starting point. Any system that presents the whole protocol at once is a machine for manufacturing that conclusion.

---

## New Goals

### G8 — One line at a time
- **Goal statement:** Exactly one protocol line is *active* (in introduction) at any moment. The next line does not appear until the current line has completed its introduction window (default **14 days**) and the user has affirmed it is holding. The ladder is fixed and dependency-ordered; the user may extend a line indefinitely but may not skip ahead or run two in parallel.
- **Why it's load-bearing:** Prevents F6. The order is the product. Each line removes a failure cause for the line that follows it, so sequence is not a UX nicety — it's the mechanism.
- **Acceptance test:** Attempt to activate a second line while one is in its window. The UI must offer no path to do so. Confirm the ladder advances only via the affirmation prompt at the morning confirm on day 15+.
- **Feature veto example:** Rejects a habit *list* or habit *grid* — any surface showing all lines at once with their states. Seeing the whole protocol is the F6 trigger. Established lines are visible only as blocks in the day draft; future lines are not visible at all.

### G9 — Ambient guardrails, not a compliance officer
- **Goal statement:** A guardrail is a **time-anchored, single-sentence, one-tap-dismissible cue** that states the line and asks for nothing. Maximum **3 cues per day**, total, across all established lines. **The app never records whether a line was kept.** No streaks, no percentage-kept, no adherence chart, no "you missed," no red anything. The app knows what line is active. It does not know how you did.
- **Why it's load-bearing:** This is the *entire* defense of Commitment 1 under the new scope. The moment the app can measure compliance, it can imply failure — and a planning tool that makes its user feel bad about his life has become a cost of that life. Advancement is therefore **time-based plus one affirmation**, never adherence-measured. That single design decision is what allows a habit-forming capability to exist inside an app that has banned habit-engine mechanics.
- **Acceptance test:** Grep the schema for any per-day, per-line completion field. Must be zero. Grep the UI for any streak, count, percentage, or check-history element. Must be zero. Confirm every cue is dismissible in one tap and generates no state.
- **Feature veto example:** Rejects the daily habit checkbox — the most standard habit-app feature in existence, and a direct implementation of F6's shame loop.

---

## Amended Anti-Goals

**Anti-Goal 3 (amended) — Not a habit *scoring* engine.** The app introduces behaviors; it never grades them. No streaks, points, badges, completion celebrations, adherence percentages, or check histories. Advancement up the ladder is by calendar plus a single question at the morning confirm: *"Is this one holding?"* → **Holding** (advance) / **Give it more time** (extend, no penalty, no comment, unlimited times).

**Anti-Goal 4 (amended) — Not a notification engine.** The cap rises from 1 to a hard ceiling of **1 morning push + 3 protocol cues per day**. Every cue is: identical in form, silent-capable, one line, one-tap dismissed, and about a *line* — never about a task, never containing a count, never containing a judgment. This ceiling is permanent and is not subject to the 60-Day Adherence Gate.

All other anti-goals stand unchanged.

---

## The Ladder (V1 fixed sequence)

Ordering principle: **each line removes a failure cause for the next.** Rationale is recorded so the sequence can be argued with rather than merely obeyed.

| # | Line | Why here |
|---|---|---|
| 1 | **Fixed wake. No alarm negotiation, no weekend drift.** | The keystone. Every other line hangs off a known start. |
| 2 | **Protect the sleep that makes #1 survivable:** same bedtime, phone charges in another room, **no water in the last hour before bed.** | Fixed wake without protected sleep is just chronic deprivation. This is what makes line 1 hold rather than break. |
| 3 | **No phone for the first hour.** | The first input sets the day's baseline. Requires a reliable wake to exist at all. |
| 4 | **Light, water, movement. Coffee after, not before.** | Fills the hour that line 3 just emptied. An emptied hour with nothing in it refills itself with the phone. |
| 5 | **Twenty minutes of stillness.** | Tolerating an unstimulated mind is only possible once the phone is out of the first hour. |
| 6 | **Deep work block before anything reactive. 90 minutes on the thing that compounds.** | The payoff line. Stillness is the training for it. |
| 7 | **Reactive work, batched — not continuous.** | Meaningless until there is a deep-work block for it to be sequenced *after*. |
| 8 | **Hard stop on work. A line where the laptop closes.** | Only enforceable once the day's work has a shape (6 + 7) to be finished. |
| 9 | **Train. Scheduled, non-negotiable, same slots weekly.** | Needs the hard stop to have a slot to live in. |
| 10 | **Eat the same boring things most days.** | Pure decision-tax removal. Late because it is additive, not structural. |
| 11 | **Evening is analog.** | The last and hardest. Requires 8, 9, and 2 already standing. |

**Two decisions made on the owner's behalf — override if wrong:**
1. The source protocol says *"if you only keep four: fixed wake, first hour offline, deep work before reactive…"* — those are lines 1, 3, and 6. Bedtime/water is inserted at position 2 anyway, because a fixed wake that isn't slept for collapses inside three weeks and takes the ladder with it. It's the cheapest line and the highest leverage on line 1.
2. At 14 days per line, the full ladder runs ~5.5 months — which lands almost exactly on the six-month horizon of the North Star instrument. That is a coincidence, but a convenient one: the app should be finished teaching at roughly the moment it must prove it deserved to be kept.

---

## Amended V1 Scope Boundary

Items 1–10 stand. Add, and nothing further:

11. **Protocol ladder** — the fixed ordered list above; exactly one active line; established lines and the active line only, no future visibility.
12. **Guardrail cues** — time-anchored to the user's own clock, ≤ 3/day total, one sentence, one-tap dismiss, zero state written.
13. **Line advancement** — on day 15+ of a line's window, one question appended to the morning confirm: *Holding* / *Give it more time*. No other prompt, ever.
14. **Established lines that occupy time** (stillness, deep work, train) auto-place into the daily draft **as recurring blocks — reusing V1 item 5**, not new machinery. They consume capacity in the G4 meter like any other commitment. This is the join between the two halves of the app.

**Unchanged:** the 6-minute ceiling (G2) — cues are not time-in-app, and if the protocol layer starts pulling the user *into* the app, the layer is wrong. **Unchanged:** the 60-Day Adherence Gate governs everything beyond this closed list of 14.
