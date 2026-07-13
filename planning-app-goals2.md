# Personal Planning App — Foundation Goals Document

This document is the arbiter for every scope and design decision in this build. If a proposed feature cannot be evaluated against a goal here, the feature waits until it can be.

---

# Part 1: Reasoning (read once, then live by Part 2)

## Step 1 — Failure Autopsy

Why builders abandon their own planning apps within 90 days — mechanisms, not symptoms:

**1. The input-cost inversion.** The daily cost of feeding the app stays constant while the perceived payoff decays after the novelty phase. The day the planning ritual costs more than the disorder it prevents, the user skips a day. Skipping isn't the death — the *compounding* is: one skipped day leaves stale state, stale state makes the next open more expensive (a backlog to triage), which makes skipping again more attractive. Abandonment is a death spiral seeded by a single skip, and most apps actively punish the returning user.

**2. The builder's treadmill.** For a self-built tool, *building* is more rewarding than *using*. Every friction encountered gets answered with a new feature instead of a removal. Feature count grows, surface area grows, maintenance burden grows, and within weeks the app is a hobby project wearing a productivity app's clothes. The tool dies not from lack of features but from the builder's inability to stop adding them.

**3. Plan-reality divergence (schedule fiction).** Time-blocking demands a 7am plan that reality shreds by 10am. If mid-day correction costs more than seconds, the user stops correcting. An uncorrected plan is fiction, and a fictional plan trains the user — within about two weeks — to stop consulting the app at all. The app that's hard to *replan* in is an app that's easy to ignore.

**4. Overcommitment blindness.** Apps accept unlimited tasks per day with no capacity arithmetic. The user chronically plans 140% days, guaranteeing an end-of-day failure feeling. Humans abandon tools that reliably make them feel behind. This is a mechanical flaw (no budget check at plan time), not a discipline flaw, but the user experiences it as personal failure and blames themselves right up until they quit.

**5. The task graveyard / rollover guilt pile.** Incomplete tasks either silently vanish (the app loses trust as a system of record) or accumulate as red overdue badges (the app becomes emotionally aversive to open). Both paths erode the one thing a planning app needs: the user's willingness to look at it. Without a *dignified decay path* for tasks that were never going to happen, the list rots and the user stops opening it to avoid the shame.

## Step 2 — Behavioral Core Loop

The single loop this app must win is the **three-touch day**:

| Touch | When | Job | Time budget |
|---|---|---|---|
| **Morning confirm** | First open of day | Review the *pre-drafted* plan, edit, commit | ≤ 3 min |
| **Midday adjust** | 0–2 times, as reality hits | Bump, shrink, or kill one item | ≤ 30 sec each |
| **Evening sweep** | Last open of day | One-tap done / roll / kill on each remaining item | ≤ 90 sec |

**Total daily time-in-app ceiling: 6 minutes.** This is a hard design constraint, not an aspiration. Every screen, interaction, and feature is evaluated against it. One optional ~10-minute weekly session (reviewing the decay pile) is the only sanctioned exception.

The critical framing: the morning touch is **edit-not-create**. The user never starts from a blank slate. If the app can't draft the day itself, the 3-minute budget is impossible and Failure Mode 1 wins.

## Step 3 — Proactivity Definition

"Proactive" means exactly these buildable behaviors, nothing vaguer:

1. **The app drafts tomorrow tonight.** Every day's plan is auto-assembled from: calendar commitments (imported read-only), recurring blocks (gym schedule, standing meetings), and rolled-forward tasks. The user's job is editing a draft, never authoring a plan.
2. **Overcommitment is flagged at plan time, in the plan view.** Budget arithmetic (sum of task estimates vs. available non-calendar hours) is shown as a capacity meter the moment the draft is displayed — before the day starts, when it's still fixable.
3. **Incomplete tasks roll forward automatically** — no manual triage, no confirmation dialogs.
4. **Rolled tasks decay automatically.** After 3 rolls, a task is demoted out of the daily view into a weekly pile. The daily view is self-cleaning.
5. **Deadline proximity surfaces in the draft** ("due in 2 days") rather than as an alert.

**The dividing line between good and bad proactivity:** effort-reducing proactivity is *pull-based* — it does work before the user arrives and displays results at moments the user already chose to look. Fatigue-generating proactivity is *push-based* — it interrupts. Hard rule: **maximum one push notification per day** (optional "your plan is ready" in the morning), and it is the same notification every day so it never demands cognitive triage. Everything else lives in-app. A proactive app is one that has already done the work when you open it — not one that keeps asking you to open it.

## Step 4 — Tension Resolution: Time Budgeting vs. Super Simple

Committed position: **this app budgets forward and never accounts backward.**

- Every task gets a duration from a fixed set of one-tap chips: **15 / 30 / 60 / 120 minutes**. No free-form duration entry, no minute precision.
- The app sums those chips against available capacity (waking hours minus calendar commitments) and shows a single per-day capacity meter.
- **There are no timers, no start/stop, no actual-vs-planned logging, no time tracking of any kind — permanently.**

Why this resolves the tension: the *only* decision time-budgeting needs to inform is "is today overcommitted?" That decision needs roughly ±20% day-level accuracy, which one-tap chips deliver. Tracking actuals would add the single largest input-friction source in the productivity genre to buy precision the core decision doesn't need. The data pipeline is therefore: one tap at capture + calendar import. Total budgeting overhead per task: under one second.

## Step 5 — Goal Derivation

Each goal below traces to a numbered failure mode (F1–F5) and the loop/proactivity/budgeting positions above.

---

# Part 2: The Deliverables

## North Star

### The Prime Directive

**Lighten the carrying of a full life.**

A full life — career, home, body, craft, play — generates a constant background load: the remembering, the arranging, the arithmetic of what fits into a day. This app exists to shoulder that load so the person's finite attention is spent on *living* rather than on administering living. And it must never, in exchange, cost more than it carries, demand more than it gives, or leave its user feeling smaller than he was before he opened it.

Everything else in this document is an implementation of that sentence.

### The Three Commitments (the lens for every decision)

Every goal, feature, screen, and line of copy is judged against these, in this order:

1. **First, do no harm.** The app must never be a source of shame, urgency, or debt. No interaction may leave the user feeling behind, judged, or obligated to the app itself. A planning tool that makes its user feel bad about his life has become a cost of that life — the opposite of its purpose. *(This commitment governs G4, G5, G7 and Anti-Goals 3–4.)*
2. **Serve before being summoned.** The highest form of help is work already done: the day already drafted, the stale tasks already retired, the arithmetic already run. The app earns its place by having quietly set the table, never by calling the user to it. *(This commitment governs G1, G7 and the Step-3 proactivity rules.)*
3. **Return more than it takes.** Every minute and every tap the app costs must buy back more than a minute of order, clarity, or calm. The moment that exchange goes negative anywhere in the design, the design is wrong — remove, don't add. *(This commitment governs G2, G3, G6 and the 6-minute ceiling.)*

### The Instrument (how we know the directive is being honored)

An improved life can't be measured directly, but it has one honest observable — revealed preference. A person keeps freely choosing, month after month, only the tools that genuinely make his life lighter:

**The user still voluntarily completes the three-touch loop (morning confirm, midday adjust, evening sweep) at least 5 days a week in month six, with a median daily time-in-app under 6 minutes.**

This metric is not the purpose; it is the *evidence* of the purpose. If the number is ever achieved by pressure, habit-hacking, or engagement mechanics rather than by the app deserving it, the directive has been violated even though the instrument reads green — which is exactly why the anti-goals ban every mechanism that could fake it.

## Product Goals

### G1 — Edit-not-create mornings
- **Goal statement:** On any given morning, a committed daily plan is reachable in ≤ 3 minutes and ≤ 10 interactions, because the app presents a complete draft (calendar + recurring + rolled tasks) the moment it opens. A blank planning screen is a bug.
- **Why it's load-bearing:** Prevents F1 (input-cost inversion). The morning ritual is the highest-frequency cost in the system; if it requires authorship instead of editing, its cost eventually exceeds its payoff and the skip-spiral begins.
- **Acceptance test:** With a populated calendar and 5 rolled tasks, cold-open the app at 7am and reach a committed plan; measure wall-clock time and interaction count across 5 consecutive real mornings. All 5 must pass ≤ 3 min / ≤ 10 interactions.
- **Feature veto example:** Rejects a drag-and-drop daily canvas as the primary planning surface — free-form arrangement is authorship, and authorship blows the interaction budget.

### G2 — The 6-minute ceiling
- **Goal statement:** Median total daily time-in-app, measured over any rolling 30-day window of active use, is ≤ 6 minutes (excluding one optional weekly review session).
- **Why it's load-bearing:** Prevents F2 (builder's treadmill) structurally: any feature that invites lingering — dashboards, stats, browsing — mathematically violates the ceiling, so the ceiling functions as an automatic feature veto that doesn't depend on the builder's self-restraint.
- **Acceptance test:** Instrument foreground session time (this is the one metric the app records about the user). After 30 days of real use, median daily total ≤ 6 min.
- **Feature veto example:** Rejects an analytics/insights dashboard ("your week in review," completion trends). It exists only to be lingered over.

### G3 — 30-second replans
- **Goal statement:** Any single mid-day plan change — defer a task to tomorrow, shrink its duration chip, kill it, or reorder it — completes in ≤ 2 taps from the day view.
- **Why it's load-bearing:** Prevents F3 (schedule fiction). The plan stays authoritative only if correcting it costs less than ignoring it; 2 taps is the price point at which correction beats ignoring.
- **Acceptance test:** Enumerate the four change types; from the day view, each is demonstrably ≤ 2 taps with no confirmation dialogs and no cascade of downstream edits.
- **Feature veto example:** Rejects minute-precise scheduled start/end times for tasks. Precise times mean one slipped task forces cascade re-editing of everything after it — the exact mechanism that makes plans fiction. Tasks live in coarse day segments (morning / afternoon / evening), ordered but not clocked.

### G4 — Overcommitment is impossible to miss
- **Goal statement:** Any day whose summed task chips exceed available capacity (waking hours minus calendar commitments) displays an unmissable over-budget state in the plan view *before* the plan is committed. Binary condition: there is no path to committing an overbooked day without having seen the meter.
- **Why it's load-bearing:** Prevents F4 (overcommitment blindness). Chronic 140% days manufacture the daily failure feeling that gets tools abandoned; the fix is arithmetic at plan time, not discipline.
- **Acceptance test:** Load a day with 10 hours of chips against 8 available hours; the over-budget state must be visible on the commit screen without scrolling or navigation. Verify the inverse for an under-budget day.
- **Feature veto example:** Rejects priority levels (P1/P2/P3) as the mechanism for handling too-full days. Priorities let the user *rank* an impossible day instead of *shrinking* it — they're a workaround for the problem the capacity meter actually solves.

### G5 — Dignified decay, zero guilt
- **Goal statement:** Incomplete tasks roll forward automatically with zero user action. After 3 rolls, a task is auto-demoted out of the daily view into a weekly pile surfaced once per week. The daily view displays no overdue badges, no overdue counts, no red states, ever.
- **Why it's load-bearing:** Prevents F5 (task graveyard). Tasks that were never going to happen need an exit path that neither loses them (trust) nor shames the user (aversion). Self-cleaning daily views keep the app emotionally cheap to open.
- **Acceptance test:** Create a task, leave it incomplete for 3 consecutive days: it must appear on days 1–3 without action and be absent from day 4's daily view while present in the weekly pile. Grep the UI for any overdue-count or overdue-badge element: must be zero.
- **Feature veto example:** Rejects an "Overdue" section or badge count on the day view — the single most standard to-do-app feature, and a direct implementation of Failure Mode 5.

### G6 — Sub-10-second capture
- **Goal statement:** Adding a task from anywhere in the app takes ≤ 10 seconds and requires exactly two inputs: text and one duration chip tap. Every other field is optional or nonexistent.
- **Why it's load-bearing:** Prevents F1 at the capture point and protects the Step-4 budgeting position: the capacity meter (G4) only works if every task has a duration, and duration only gets supplied universally if it costs one tap. Required metadata at capture is where task entry goes to die.
- **Acceptance test:** From any screen, capture "call plumber, 15 min" and return to the prior screen in ≤ 10 seconds. Audit the capture form: any required field beyond text + chip is a failure.
- **Feature veto example:** Rejects required project/category/tag assignment at capture. The multi-domain life (career, garage, fitness, golf, gaming) is real, but domains can be an optional single-tap label at most — never a gate in front of capture.

### G7 — One-tap cold restart
- **Goal statement:** After skipping the app for up to 7 consecutive days, returning to a committed, current plan takes one action ("rebuild today"): stale items are already auto-rolled or decayed per G5, and the app presents zero backlog-triage work.
- **Why it's load-bearing:** Kills the F1 death spiral at its ignition point. Every planning app gets skipped eventually; the ones that survive are the ones where the returning user is greeted with a clean drafted day instead of a week of rotted state demanding cleanup.
- **Acceptance test:** Populate a realistic week, then simulate 7 days of no opens. On return, count actions to a committed today-plan: must be 1, with no accumulated dialogs, prompts, or triage lists.
- **Feature veto example:** Rejects streaks, chains, and any "don't break it" mechanic. Streaks convert an absence into a punishment, which is precisely the mechanism this goal exists to defuse.

## Anti-Goals

Permanent, not deferred:

1. **Not a time tracker.** The app never records how time was actually spent — no timers, no actuals, no planned-vs-actual reports. It budgets forward only; accounting backward is the friction source that kills simple apps.
2. **Not a project management system.** No task hierarchies, subtasks, dependencies, milestones, or Gantt views. A garage build is represented as a stream of individually captured tasks, not a managed project.
3. **Not a habit/gamification engine.** No streaks, points, badges, or completion celebrations. Gamification punishes absence and manufactures engagement — both violate G7 and G2.
4. **Not a notification engine.** One optional, identical morning push, maximum, forever. The app earns opens by having the day ready, not by asking for them.
5. **Not a second brain.** No notes, documents, links archive, or reference storage. Anything that gives the app archival gravity turns visits into browsing sessions and violates the 6-minute ceiling.
6. **Not a system of record for the calendar.** Calendar data is imported read-only; the app never creates or edits calendar events. Two-way sync is a permanent maintenance tax on a solo maintainer and a top cause of self-built-tool collapse.

## V1 Scope Boundary

V1 is exactly this closed list — nothing else ships:

1. Task capture: text + one duration chip (15/30/60/120), optional single-tap domain label
2. Auto-drafted daily plan for today and tomorrow: ordered tasks in coarse segments (morning / afternoon / evening), no clock times
3. Read-only calendar import for fixed commitments
4. Per-day capacity meter (chip sum vs. available hours) with unmissable over-budget state at commit
5. Recurring blocks (gym, standing commitments) that auto-place into drafts
6. Evening sweep: one-tap done / roll / kill per item
7. Auto-rollover with 3-roll decay into a weekly pile, plus the weekly pile view
8. One-tap cold restart ("rebuild today")
9. One optional daily push notification ("your plan is ready")
10. Session-time instrumentation (the sole metric, in service of G2's acceptance test)

**The one expansion condition — the 60-Day Adherence Gate:** the boundary may expand only after 60 consecutive days in which the app was used ≥ 5 days per week AND median daily time-in-app was ≤ 6 minutes. Adherence must be proven before capability is added; there is no other trigger, including "this feature would be easy to add."

## Handoff Note for Claude Code

This goals document is the arbiter for every implementation decision in this project; when a design question arises, resolve it by finding the governing goal (G1–G7) rather than by asking what similar apps do. Any proposed feature, screen, field, or setting must be tested against the feature-veto examples and the anti-goals — if it resembles a vetoed feature or serves an anti-goal, reject it without discussion, and if it adds to the daily interaction cost, it must pay for itself against the 6-minute ceiling (G2) and the interaction budgets in G1, G3, and G6. The V1 scope boundary is a closed list: do not add features outside it for any reason except the 60-Day Adherence Gate, even if the user asks casually mid-session — instead, point back to this document and ask whether they want to formally amend it. Default to removing friction over adding capability; when in doubt, the simpler implementation that keeps the daily loop under budget is the correct one.
