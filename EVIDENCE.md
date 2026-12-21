# Evidence log — what usage taught, and what it cost

Engine-relevant history, distilled from the predecessor and continued here.
The design docs (`docs/README.md` routes to them) hold the positions these
lessons produced; this file holds the receipts. Read it when a change would
revisit a settled question — the entry usually says what it already cost to
learn.

One incident or one mining pass per entry: what the logs showed, what it cost,
and the lesson that survived. A few lines each. An entry that has grown into a
session report has drifted off this altitude and belongs back at it — the
detail lives in the job store and the transcripts, which is where a later pass
will look anyway. Every number carries the window it was counted over and what
exactly was counted. A lesson that became a durable rule is stated in the
owning `docs/` doc, and the entry points at it.

Entries say what was true when they were written. The 2026-09-12 entry retired
the earlier surface — the `fan`, `turn`, `steer` and `jobs` verbs, flags such
as `--resume-from`, `--with-from` and `--coordinate-file`, and the stamped job
directories with their random-suffix reservation — for `envoy run <job> --with
<voice>`, and 2026-09-21 gave a reused name generations instead of a refusal.
`internal/steer` is `internal/prose`, and an entry citing `DESIGN.md` means the
design that `docs/` now holds. Several entries end on a "compare next pass"
line: the open questions a mining pass checks first.

Mining the store: jobs live under `~/.local/state/envoy/jobs/<project>/`, and a
fan-out's `group.json` sits in its job directory with each member's
`meta.json` one level deeper, so glob both depths. Field truth is
`internal/job`; records of meta schema 9 and earlier carry a worded `error`
string where later ones carry the `failure` object. The transcripts' evidence
is the command shapes — flags chosen, dispatches chained, collect piped
through anything, coordinates recovered by hand — and the narration around
each workaround.

- **2026-07-03 — engine born** from the `/pair-coding` screen-scraping
  postmortem: headless turns, files as return values.
- **2026-07-06 — the close-hang.** A timed-out provider left grandchildren
  holding the stdio pipes; the stream-close event never fired and the runner
  hung. Fix: process exit and stream EOF are separate observations, with an
  exit → grace → SIGKILL escalation. This is why the Go port passes raw pipe
  fds instead of exec's managed pipes.
- **2026-07-10 — lifecycle hardening.** Provider turns moved into their own
  process group; atomic metadata gained runner/provider PIDs and prompt
  state; collection became idempotent; pending discovery learned to
  distinguish orphaned from abandoned work.
- **2026-07-11 — the buffered-watch incident.** A consult burned 20 minutes
  on a false hang diagnosis because `--output-format json` emitted one
  buffered result while `tail -f raw.log` implied live evidence. Fixes that
  stand: realtime `stream-json`, runner-owned heartbeats in `progress.log`,
  watch demoted to observation, transcript-evidence recovery for the window
  before the first stream event. Two boundary races closed the same day:
  stale locks are never auto-reclaimed over a possible orphan, and an
  observed terminal envelope beats a cap that fires during cleanup.
- **2026-07-25 — Go port (this repo).** Contract preserved against the JS
  reference; the old integration scenarios re-expressed against the built
  binary, race-instrumented. Same day: jobs moved to the central hidden
  store, and the first dogfood dispatch (an opus review of this repo)
  exercised the claude driver, central storage, and the coordinate block on
  a real provider.
- **2026-07-25 — resolved-model observation.** `--model opus` provably ran
  `claude-opus-5`, but only `raw.log` knew: the alias is a rolling "latest"
  pointer and the engine echoed only the request. Added
  `providerReportedModel` — the provider's own init-event statement,
  surfaced in progress and collect. The boundary it sharpened: *observed* is
  recordable, *inferred* stays forbidden.
- **2026-07-26 — the caller-facing prose became a package.** A prompt-
  engineering pass found the same recovery rule written twelve ways across
  the runner, both drivers, and collect, already drifting; a resume
  *fragment* that made the caller assemble a command and silently dropped
  the original turn's `--allow-write`; status words with no gloss; and
  dispatch prose naming one specific caller harness. `internal/steer` now
  owns every sentence: drivers report causes, steer prescribes. The rule
  that generalizes — **a recovery line may prescribe only what the engine
  observed, and must hand over a runnable command, not a fragment.**
- **2026-07-26 — fan-out.** Real use wanted one prompt on two models ~10% of
  the time, and doing it with two dispatches made the caller hold a two-job
  ledger and answer a question the engine should have absorbed ("one voice is
  back, synthesize now or wait?"). `envoy fan` collapses it to one dispatch,
  one completion, one collect. It cost no lifecycle change — the runner was
  already instance-clean — which is exactly the test of whether a feature
  belongs in this engine: *supervision and presentation, yes; new turn
  semantics, no.*
- **2026-07-26 — the stale-binary dispatch.** The skills learned `envoy fan`
  hours before the binary on PATH did; the dispatch failed and the calling
  agent silently fell back to two separate turns — the exact two-job ledger
  fan exists to absorb. No engine change: the lesson is operational. A
  contract taught to callers ships when the installed binary does, so
  `make install` comes before the skill edit, not after the next incident.
- **2026-07-27 — the same-second collision.** Two round-2 resumes dispatched
  with `&` in one command started in the same second, derived the same
  stamp+label job dir, and ran in it together: both runners overwrote one
  `meta.json` and `result.md`, and one member's answer survived only in
  `last-message.txt`. Root cause: stat-then-`MkdirAll`, where `MkdirAll`
  succeeds on a dir that already exists. Fix: `Mkdir` with a random suffix on
  `EEXIST` — creation itself is the collision check, and a concurrency test
  races eight same-second dispatches to keep it that way.
- **2026-07-28 — four days of dogfood logs read back.** All 37 turns had ended
  ok; every friction lived in how agents drove the CLI, not in the lifecycle.
  Three affordances the logs paid for: `fan --resume-from` (the round-2-after-
  fan pattern had been hand-rolled three ways in three days, one of them the
  collision above), `collect --result-only` / `--status-only` (nearly every
  collect was being trimmed through `sed`/`head`, because the result body and
  the preamble compete for the caller's context), and a group watch command
  whose glob sat inside shell quotes and could never run as printed. The lesson
  that generalizes: **the engine's own job store is its usage lab — read it
  before inventing features, and after shipping them.** The same-day review
  round caught the new features' own gaps, each pinned by a red test: a round
  that could dispatch partially when a member's session was held elsewhere,
  two contradictory definitions of "resumable", and `collectedAt` stamped over
  a result that never reached the caller.
- **2026-07-28 — steer, and the live-input research it banked.** Verified live
  (claude 2.1.220, codex 0.144.6): claude's `--input-format stream-json` accepts
  further user messages but **queues each as its own turn**, so the in-flight
  turn never sees it, and stdin EOF arriving after an idle result makes the CLI
  linger for minutes; codex exec reads stdin once at dispatch and has no channel
  at all. "Steering" a live turn is therefore scheduling a second turn, and
  delivering one would make the job multi-turn — per-message prompt state,
  aggregate statuses, kill-based teardown — at which point the schema's singular
  `promptState`/`providerTerminalAt` stop being honest. It fails the admission
  test fan passed: fan cost zero lifecycle change, this reshapes driver, runner,
  schema, and collect. Shipped instead: `envoy steer` as pure state inspection,
  always "not delivered" plus the one runnable follow-up. If steer refusals ever
  pile up in the store, that is the evidence an opt-in streaming turn would need.
- **2026-07-29 — cross-phase continuation: `turn --resume-from`,
  `fan --with-from`.** Consult ran at the top of a host session and review at
  the bottom, and the consult session — the voice's whole built model of the
  plan — died at the skill boundary: every review dispatched cold and re-derived
  its context. The primitives existed; the shape did not — a follow-up anchored
  on a *job dir* hours later, and a fan whose members mix one continued
  conversation with cold ones. The job dir is the right anchor because a resumed
  claude conversation continues under a fresh id: a remembered session id
  silently forks the conversation at a stale point, while the records always
  name the current head. Settled in the same pass: the cap never inherits (it is
  phase policy — a 30-minute consult continues into a 60-minute review), write
  intent inherits and may only widen, and the provider cannot change (carrying
  context to another family is prompt authorship, not continuation). Deferred:
  job discovery, until usage-lab evidence showed callers actually fumbling for
  old jobs — which arrived on 07-31.
- **2026-07-31 — three days of logs: the cap that lied, and the coordinate
  callers kept rebuilding.** Window `2026-07-29` → `2026-07-31T13:39`: 78 turns
  in the store, 145 envoy invocations across 24 sessions. Read with the caveat
  that the calling skills changed underneath the window, so caller-side friction
  dates to a skill version, not only to the engine.

  **The cap's envelope contradicted the job's own record.** Both timeouts in the
  window were the same shape — the provider announced its thread, then streamed
  nothing for the whole cap, 60 minutes once and 30 the next day — while the
  envelope said only that reaching the cap "is not evidence the provider hung".
  True of the mechanism, wrong for the run: one caller diagnosed the stall by
  hand from `stderr.log`, and the next believed the envelope and wrote a "finish
  what you started" follow-up into a session that had produced nothing. A capped
  turn now reports the stream it observed. The cap's *behavior* is unchanged —
  still a wall-clock deadline, never a stall detector. **Not acting on an
  observation is not a reason to withhold it.**

  **`envoy jobs`, which retired a settled non-goal.** Callers rebuilt job paths
  by hand in 22 of 136 envoy shell calls: five guesses at the stamp-and-label
  dir, all five naming a directory that did not exist (the stamp is the dispatch
  second, which nothing but the dispatch knows), and ten reaches into the host
  harness's private task file to grep back the `out-dir:` envoy had already
  printed. Also found: bare `envoy collect` already meant "this project's newest
  job" and was used that way zero times in 145 invocations — an affordance the
  caller docs never taught, fixed in the skill rather than the engine.

  **The review round is the other half of the lesson.** A cold reviewer found
  both new sentences overclaiming in precisely the way this pass was fixing: the
  cap read its stream *after* teardown, so a provider that emitted once while
  being killed was reported as "quiet for 0s" when it had been silent the whole
  cap — the engine describing its own cleanup back as provider work; and
  "streamed nothing" conflated raw bytes with parseable events. It also found
  `jobs` and `pending` reporting an unreadable or mistyped store as an empty one,
  and, in round two, that the first fix for that had been layered beside the old
  path rather than replacing it. **A sentence reporting an observation must be
  pinned to the instant and the channel it was observed on.** Recounting the
  window at the reviewer's insistence corrected several figures — the first
  count had measured rows mentioning envoy, not invocations, over a window that
  started a day late.
- **2026-08-02 — the preamble callers kept `sed`-ing past.** Window `2026-07-25`
  → `2026-08-01`: of 158 `envoy collect` invocations across 40 sessions, 33
  piped the output into `head`/`tail`/`sed`, and 14 of those jumped straight to
  the payload — `sed -n '/--- result.md ---/,$p'` and five other spellings of
  one idea, some in sessions that had used `--result-only` minutes earlier.
  Thirteen lines of coordinates stood in front of every answer, so the cheapest
  reflex was to skip them — which also discarded the follow-up commands: one
  session then hand-assembled `envoy turn --resume <id>` without the `--cwd`
  collect had printed for it. The aggregate saving is small (~590 bytes against
  a mean 8.9KB result); the case is where it lands, on the convergence rounds
  where a reviewer answers in 87 bytes and the preamble ran seven times longer
  than the payload. **A field that only a failure makes actionable is noise on
  a success.**

  The first cut gated on `status != ok` and a cold review found it wrong at
  both edges: an ok turn whose `result.md` will not read is sent to `raw.log`
  by its own next line, from a block that had just withheld the paths — the
  exact "prescription pointing at files the block withheld" this change existed
  to prevent. The tier follows **delivery** (ok *and* the payload reads). The
  same round killed a carve-out that had looked principled — printing the
  settings line when the reported model differed from the requested one — since
  `opus` against `claude-opus-5` is the provider's own alias resolution, so
  inequality cannot separate resolution from substitution and the exception
  would have fired on every ordinary claude dispatch. **A gate that cannot be
  computed from an observation is inference wearing a condition.** Rebutted the
  same round: gating each log path on the recovery branch that names it. The
  three streams are one affordance, and per-branch rules buy one line on a job
  already in trouble at the price of a block whose shape you cannot predict.
- **2026-08-02 — the suite was mostly race-runtime exit sleep.** `make test`
  took ~105s and nobody had asked why. Not the code: the harness builds the CLI
  with `-race` deliberately — the runner's goroutines live in that subprocess,
  so a race-built *test* process would not see them — and the race runtime
  sleeps `atexit_sleep_ms=1000` before every process exit. Every test spawns at
  least one envoy, so the suite paid that second ~100 times. `GORACE=atexit_sleep_ms=0`
  in the harness's subprocess environment: **105s → 17s**, same tests, same race
  build, detection during the run untouched. The in-session diagnosis measured
  the symptom right (~1.1s per race-built invocation against ~0.1s plain, at 5%
  CPU) and named the cause only as "teardown"; the review named the knob.
  **A per-process cost multiplied by a serial suite is worth one measurement
  before it is worth an architecture** — splitting the target, race-building
  only the concurrency tests, and `t.Parallel()` were all considered, and all
  trade coverage or determinism for what was one env var.
- **2026-08-03 — the mid-turn codex stall is codex's, and the rollout proves
  it.** A headroom consult round 2 accepted its prompt, streamed 7 events in
  14s, then sat silent for 23 minutes with the process alive until the caller
  SIGTERMed it and finished the round by hand in interactive `codex resume` —
  raising the question of whether envoy's stdin/pipe mechanics had wedged the
  turn. The arbiter is codex's own rollout file, which writes independently of
  envoy's pipes: it shows the delivered prompt, the same last reasoning item,
  one lone `token_count` 15 minutes into the silence (348 output tokens for the
  hung response; rate limits at 7%), and nothing else — the client stalled
  mid-turn between API responses, and the manual resume of the same session
  proceeded instantly, so session state was undamaged. Not a one-off: of all
  store jobs started since 2026-07-25, six codex turns (no claude turns) ended
  more than 2 minutes after their last provider output, and a second rollout
  read showed the identical signature — a reasoning item, then nothing for 50
  minutes. Codex-cli 0.144.x client/stream defect; nothing to fix in the
  engine, and the incident validates two paid-for positions: the progress line's
  `last_provider_activity` climbing against a frozen event count is what let the
  caller see the stall, and recovery's `accepted → resume` was exactly the
  action that worked. **When a codex turn goes quiet, read the rollout before
  suspecting the harness — it is the one channel envoy cannot block.**
- **2026-08-28 — 221 caller sessions: the engine held, the handoff did not.**
  An obelisk sweep of every host session that ran envoy (1,970 invocations;
  926 jobs on disk, 96% ok; codex median 6.1m, p90 10.7m; first collect
  landing within 2 minutes of `endedAt` in 495 of 513 joins) found the friction
  almost entirely in the seam between the skills and the harness. **Coordinate
  fetch:** the skills said "relay the coordinate block", the harness hides a
  background task's stdout, so 159 sessions ran `sleep N; cat <task-output>`
  359 times, 36% of them empty and retried with longer sleeps — the single
  largest round-loser. Fixed by `--coordinate-file`; a codex consult rejected
  `jobs --newest` for lacking dispatch correlation (same-project concurrent
  dispatch, name-ordered listing, block printed before the first meta write).
  **Warm-voice refusal:** review's default `fan --with-from <consult-out-dir>`
  is refused when the consult was itself a fan-out (3 refusals, 20 sessions
  that found `…/codex` themselves) and the refusal offered the whole-set
  round, which seats no cold voice. Now flag-specific: `--with-from` gets
  copy-ready member flags through the one eligibility check. **Two causes,
  one envelope:** of 9 timeouts, 4 were the laptop leaving its network (the
  provider still streaming until 1–17m before the cap, then `Reconnecting…`
  events) and 5 were genuine stalls (2–3 events, silent for the whole cap).
  The consult also found what the analysis missed: the codex driver let a
  bare `error` event overwrite the outcome, so a turn that reconnected and
  completed (exit 0, `turn.completed`, 9 KB result — 08-26 review-r3) was
  recorded `failed`. Fixed: only `turn.failed` is a verdict; reconnects are a
  tallied observation printed as `provider stream:`. **Collect bypass:** 14
  direct `result.md` reads before any collect, driven by the harness
  persisting outputs over ~30 KB — 87 of 260 fan-outs exceed that from member
  results alone, so no baseline trimming can fix it; the skill line "collect
  once, read afterwards" is the fix. **Rollout:** the installed binary was
  from 08-02 against source from 08-20, both `0.4.0` — the stale-binary
  incident's shape again; the version is now bumped with every contract
  change and the skills edited only after `make install`.
- **2026-09-12 — the surface was the friction: one verb, named jobs.** An
  obelisk pass over 119 review/consult invocations found zero CLI refusals and
  every cost in orientation and handoff: the shared mechanics doc read on 81
  of 119 invocations and re-read 73 times, and the coordinate file's *path*
  failing to survive across the caller's shell calls — 123 reads of it across
  48 sessions, 59 `ls -t` guesses at the store in 21. Real use had two dispatch
  shapes (one voice; several voices) plus collect; `steer`, `jobs`, `turn`
  versus `fan`, and six dispatch flags were surface the caller learned without
  using. A codex consult settled the replacement: `run <job>` with the name
  chosen by the caller and reserved atomically (a taken name refused, never
  suffixed), voices as `provider[:model[:effort]]` or `@<job>`, and nothing to
  read back. Two reviews of the result, both cold codex: the first found the
  records still half-old — persisted commands with no reader, schema fallbacks,
  a member label that recorded the parent's name — plus three defects pinned
  red before the fix (a generated member address landing on a sibling's
  directory, `collectedAt` stamped before the block reached the caller's
  writer, and the "identical retry" turning a continuation into a cold voice
  without its budget); the second caught the fix's own regression (pending
  rendering an abandoned job's recovery from its still-running record). The
  lessons that generalize: **a record holds facts and the reader renders the
  words**, and **an address the caller chooses needs no handoff at all.**
- **2026-09-14 — primary-turn usage.** **A measurement keeps its scope and
  missing evidence through finalization.** The steward needed primary context
  from meta alone. A captured Claude Code 2.1.270 turn repeated usage across
  content blocks; its three unique responses had placeholder output counts,
  while terminal usage settled at 338 output tokens and `modelUsage` included
  a helper model. The sanitized capture lives at
  `internal/provider/testdata/claude-2.1.270-usage.jsonl`;
  `TestClaudeUsageCapture` pins its accounting, and controlled variants cover
  subagent attribution, compaction and incomplete terminal evidence. A separate
  real run verified live-to-settled metadata and a final context of 19,646
  tokens, equal to its last primary response's input/cache sum.
  `TestClaudeUsageLiveAndCollected` pins event-driven persistence and display.
  `DESIGN.md` § Primary-turn usage owns the contract and schema-9 rationale.
- **2026-09-14 — the two-assignment consult.** A caller gave two voices two
  different jobs (a design critique on one model, a product-landscape survey
  on the other). The fan-out sent one prompt, so the agent first wrote one
  brief that assigned the tasks by name, and the survey voice did the critique
  instead; it then split into two jobs and carried the two-job ledger the
  fan-out exists to absorb ("the landscape job is still running and lands
  separately"). The fan-out's value was always one dispatch, one wait, one
  collect — never equal prompts. A codex consult (`consult-r1` in this
  project's store) settled the shape: the prompt attaches to the voice
  (`--with voice=file`, `--prompt-file` the default), the group's prompt copy
  goes rather than becoming conditional, discovery keys on records, and two
  latent defects that change exposed — a manifest write failure that warned,
  ran the members anyway, then released the directory as unstarted; pending
  skipping a roster member with no record — closed with it. Its one rejected
  proposal, a JSON seat for the `=`-in-path corner, is recorded in
  `DESIGN.md` § Fan-out: several turns, one job. **Supervision only, zero lifecycle change — the same
  admission test the fan-out itself passed.**
- **2026-09-21 — provider launchers keep account choice outside the engine.**
  Bare provider binaries inherited the dispatching environment instead of
  following headroom's account board; the primary Codex account was at 98%
  weekly usage while another had room. `ENVOY_CODEX_CMD` and
  `ENVOY_CLAUDE_CMD` now supply literal command prefixes, resolved anew for
  every turn. **A launch failure never licenses falling back to the account
  the launcher was meant to avoid.** Stub launchers pin argv/environment/stdin,
  fresh and resumed turns, fan-out, stderr-only noise, refusal without
  fallback, session locks, and timeout/cancel cleanup of stubborn descendants
  with both exec and non-exec launchers. The default spawn path retains its
  argv and environment; optional `commandPrefix` preserves schema 9 and
  `providerArgv` semantics. A live smoke test with codex-cli 0.155.1 and
  `headroom launch --vendor codex --` completed both fresh and resumed turns
  on the board's already-selected second account: each child's command
  printed that account's `CODEX_HOME`, both records captured the prefix,
  and the resumed turn recalled the first turn's marker in the same session.
  Live board observations around those turns (10:46:18–10:47:54 UTC) moved
  the second account from 3% to 4% and the primary from 98% to 99%.
  Routing and continuation are verified; the board does not isolate these
  turns' billing, so the requested primary-unchanged check is inconclusive.
- **2026-09-21 — a refused name served somebody else's review.** Mined from
  the session index (Bash calls matching `envoy run `, tool results matching
  the refusal text; 2026-09-12 → 09-21, this session excluded): 155
  dispatches in 42 sessions, 62 of them literally `consult-r1` or
  `review-r1` — the skills hand every session the same names. 13 sessions
  hit "already exists"; 3 then collected the old job under the refused name
  (70 h, 108 h and 213 h stale). In the worst one the dispatch was
  `envoy run review-r1 … 2>&1 | tail -15`: the pipe turned exit 3 into a
  "completed (exit code 0)" task, `envoy collect review-r1` printed a
  nine-day-old `status: ok` review of other code, and only the content gave
  it away (10 piped dispatches in 6 sessions carry the same exposure). Every
  refusal that *was* read was read within a minute; no recorded session
  waited out a cap on a job that never ran. **Refusing a reused name did not
  prevent the wrong-job collect it was chosen to prevent; it caused it.** A
  name now addresses its latest generation (`DESIGN.md`); 113 of 117 flat
  records in the store were collected, so the held-name refusal that remains
  should be rare. Compare next pass: sessions hitting a name refusal (was 13 of 42), any
  collect whose `collected:` stamp predates the collecting session, and any
  caller that reads a `+N` directory as a fault. Revise if held-name
  refusals recur among sessions that were not concurrent, or if a caller
  continues the wrong conversation through `@<name>` after a reuse.
  Review r1 (codex, cold) raised that last case as foundational: caller A
  collects `consult-r1`, caller B reuses the name, and A's later
  `@consult-r1/codex` continues B's conversation — delivery proves receipt,
  not that the caller is done with the name. Measured exposure over the same
  window: 11 pairs of distinct sessions used one name in one project, 2
  within 24 h, and in none was the first session still calling envoy after
  the second dispatched. The hazard was real and so far unobserved; the user
  chose to remove it rather than watch for it, and a name is now scoped to
  its caller (`DESIGN.md`). Identity comes from the harness: Claude Code
  exports `CLAUDE_CODE_SESSION_ID`; codex-cli 0.155.1 exports no per-session
  variable to its shell (checked in the binary's strings), so a Codex caller
  keeps the unscoped meaning and its holds, unless something sets
  `ENVOY_CALLER` for it. Records written before this carry no `caller` and
  read as identity-less. Compare next pass: name refusals among Claude Code
  callers should be only self-holds; a Codex caller refused by another
  session's job is the signal that Codex needs an identity of its own.
  Review r2 kept one foundational point: the fallback cannot tell a pickup
  from a caller whose identity changed. The user chose to report it rather
  than refuse it, so a fell-back name and a continuation of another
  session's conversation each carry a `note:`. Compare next pass: how often
  the note fires, and whether callers that see it check the job or read past
  it — a note nobody acts on is a candidate for removal, a wrong pickup that
  carried one and was used anyway is the case for something stronger.
- **2026-09-27 — the read-only turn that could not read.** A tabtype consult
  (`consult-r1b`, claude-fable-5-1) finished ok after 6 minutes, but its
  result opened by saying the lesson files and the setup doc its brief cited
  were unreadable: 23 tool calls refused, reads outside the cwd plus
  multi-part Bash commands. envoy passed no permission flag on a turn without
  `--allow-write`, so the turn took whatever mode its settings resolved to.
  The user's is `auto`, and 70 of the 75 claude turns since 09-14 ran in it:
  across 60 turns whose briefs cited files outside the cwd, 184 were opened
  and none refused. tabtype's own `.claude/settings.local.json` sets
  `defaultMode: "bypassPermissions"`, which overrides `auto`, and a headless
  2.1.283 turn does not honor a bypass mode from settings: init reports
  `default` (`auto` with `--setting-sources user,project`), and `default`
  has no one to approve anything. A first diagnosis blamed `claude -p` for
  ignoring `auto`; its probe ran Haiku, which falls back to `default` in any
  directory. The resolved mode depends on project settings, model support
  and the `auto` classifier (the one refusal elsewhere, local-dev-cleanup
  `consult-r1`, was the classifier declining a `cat` into another account's
  transcripts), so claude turns now always run with `bypassPermissions`; the
  user trusts the prompt to keep a consult design-only. Compare next pass: a
  read-only claude turn whose `git status` changed under it is the signal
  that the prompt is not enough.
- **2026-10-01 — a schema bump read against the real store.** Moving the
  worded error, remedy and lock refusal out of `meta.json` made it schema 10.
  Run before install against the store, the new binary found all 471 records
  there (every turn and fan-out member `meta.json`, counted 2026-10-01)
  schema 9 — and name resolution read each generation's `caller` through the
  schema-strict reader, so every caller with an identity (every Claude Code
  session) reusing a name over an existing turn was refused with exit 2 as an
  unattributable generation, and `pending` in one project grew from 1 entry
  to 8, each a collected job labeled damaged. Names arrived after schema 9,
  so no earlier bump had crossed them. What stands: naming and `pending` read
  only a version-independent stamp (`DESIGN.md`, Records hold facts). Not a
  mining pass; no usage since 2026-09-27 was read for it.
- **2026-10-04 — a refusal read as a verdict sent callers after the wrong
  cause.** Store, claude turns 2026-09-14 → 10-04: 16 failed on the
  provider's safety classifier, every one category `reasoning_extraction`
  (15 consult briefs and one diagnosis brief; 4 more are indexed in the
  transcripts and gone from the store). The record held the envelope's
  terminal text — "safeguards flagged this message … try rephrasing" — as a
  provider verdict with the fix "Fix the cause it reported first", and the
  category sat in a `Details:` tag inside it. Hosts re-sent ten of the
  blocked briefs with the offending section rewritten, the reason worked out
  from that tag each time, and the first (09-17) rewrote the brief's system
  description as well; three more continued the refused session on a short
  follow-up, and all three passed. The stream had named the refusal all along:
  `model_refusal_no_fallback` plus a synthetic assistant message with
  `stop_reason: refusal`, both with category and explanation, in all 16
  streams across Claude Code 2.1.274–2.1.283. The driver now records
  `provider_refusal` from those (`docs/providers.md` § A refusal is a cause
  of its own); fed the 16 real streams it yields that cause 16 times, and a
  usage-limit failure beside them stays a verdict. No schema bump: a cause is
  an added value. The refusal carries no remedy (0.12.1): 0.12.0 told the
  caller to change what the category names "in the prompt", beside a recovery
  that continues the session on a new prompt, and the record cannot show the
  prompt was the reason. The trigger itself was the consult brief's wording and was
  fixed there (dotfiles `consult/EVIDENCE.md`, 2026-10-04). Compare next
  pass: after a `provider_refusal`, whether the caller's next dispatch
  changes what the category names or something else, and whether any refusal
  arrives in a stream shape the driver misses (a failed claude turn whose
  message says "safeguards" under cause `provider_verdict`).
- **2026-10-08 — a caller's session ending killed its turns.** Both stores,
  every turn record (mac's from 2026-09-12, mini's whole; counted 2026-10-08):
  13 of 788 `interrupted`, every one SIGTERM with the prompt accepted, in five
  incidents — a tmux server that died, two network drops and two session
  restarts (one after a usage limit), each followed by Claude Code's "didn't
  finish before the previous session ended" — for 32.5 minutes of provider
  time, 15 of them one xhigh codex review. No stop call fell in any window;
  two deliberate stops of envoy turns predate mac's store (07-30, a brief that
  grew; 08-02, a suspected hang). Probes showed the teardown: SIGTERM to the
  task's process group and every descendant, from `TaskStop`, a headless exit
  and a killed tmux server alike, which only a process outside both survived.
  Two sessions hand-rolled a detached relaunch within a day — `nohup … &
  disown` from a foreground call, and a perl double fork — each beside a
  polling waiter, one matching statuses envoy never writes. What stands
  (0.13.0): the turn runs in a process of its own, `envoy wait`, the printed
  stop, and liveness from the runner's claim on its job directory
  (`docs/turn-lifecycle-and-recovery.md` § A turn outlives its caller). Review
  caught a fan-out wait that read member endings its own way, and a collect
  and a wait that sent an orphaned member's caller round a loop. Compare next
  pass: whether a restarted caller runs `envoy wait` or re-dispatches, whether
  `stop:` replaces `TaskStop` as the cancel, and whether a script expecting
  exit 5 from a SIGTERM appears.
- **2026-10-11 — standing rules re-sent every turn, and what keeps them across
  a compaction.** planlab's steward drove one Claude conversation over six
  turns (session `8972abdc…`, its `turn_receipt` rows and each turn's
  `prompt.md`, read 2026-10-11): later turns repeated 33–87% of their prompt
  characters from earlier turns, and 17 paragraphs (5,514 characters, about
  1.4K tokens) stood in every turn, 25–34% of each prompt — the rest was earlier
  steps' outputs delivered again. Probes on Claude Code 2.1.296 (haiku): the
  appended system prompt is recorded on the first request and reused until a
  compaction; the first launch after one re-renders it from its own flags — a
  launch without them answered NONE, and a later launch passing them could not
  restore them. codex-cli 0.160.0: a resume ignores a changed
  `developer_instructions`, and after a compaction, at the next launch and four
  times mid-turn, the developer context is rebuilt from the current launch's
  config. What stands (0.14.0): `--instructions-file`, archived per job and
  passed by the engine on every launch (`docs/turn-lifecycle-and-recovery.md`
  § Continuation, `docs/providers.md` § Standing instructions ride every
  launch). Review caught a 0.13.1 collect stamping an instructed record back
  without its digest, after which the next continuation ran bare; such a record
  is schema 11. A secret-word probe answered NONE after four mid-turn claude
  compactions while the transcript's system prompt still held the secret — the
  summary said it "has not been revealed" — and a visible rule held 2 of 2.
  Compare next pass: whether steward's turns carry only their job once it
  passes the flag, whether any instructed conversation is refused for a lost
  archive, and whether a caller asks to change a conversation's rules.
- **2026-10-23 — codex refused every cwd that was not a checkout.** Store,
  every turn record (572, counted 2026-10-23): all 8 `infra` records were
  codex exiting before its thread started with `Not inside a trusted
  directory and --skip-git-repo-check was not specified.`, 0 events and
  prompt state `unknown`, from 7 sessions since 2026-09-18 — 7 cwds a Claude
  Code scratchpad, one `~/dev` — under consult's dispatch, which passes no
  `--cwd`. The wording sent one caller to `~/dev`, which codex's config
  trusts, for the same refusal before it moved to a checkout; another ran
  its next turns from a repository it made inside its scratchpad within the
  minute. codex-cli 0.162.1's exec gate is a git-root check that reads no
  trust (its source, and a bare probe from `~/dev` under the default home);
  with the flag, a fresh turn from a non-git directory and a resume of it
  ran, through headroom too, and without it the resume was refused as well.
  What stands (0.14.1): every codex launch carries `--skip-git-repo-check`
  (`docs/providers.md` § Permissions). Compare next pass: whether any codex
  turn from a non-checkout still ends `infra`, and whether another refusal
  at startup appears in a zero-event exit.
- **2026-10-24 — the command line moved onto clikit, and the pins found a
  silent uncapped turn.** Pinning every caller's invocation against the 0.14.2
  binary before the switch (28 refusals, the skills', the steward's and
  claude-steps' shapes) showed `--max-budget-usd NaN` dispatching uncapped
  with exit 0: the flag's NaN sentinel for "unset" swallowed it. A consult
  (`consult-r1`, codex) found that accepting options before the job breaks
  claude-steps, whose list of value-taking options lacked
  `--instructions-file` and so read `rules.md` as the job; a test reproduced
  it and the fix went to claude-steps with this change. A cold agent given only
  the new pages answered 9 of 10 real tasks; the one it could not was what
  `--max-budget-usd` does on a codex voice, and it named three ambiguities
  (collect's exit table, fan-out write wording, whose jobs `pending` lists),
  all reworded. Cost, 30 runs each: `envoy version` 2.9 → 3.4 ms median,
  binary 5.4 → 7.3 MB. What stands (0.15.0): `docs/README.md` § The command
  line, `docs/turn-lifecycle-and-recovery.md` § A turn outlives its caller,
  and the pins in `cmd/envoy/testdata/contract`. Compare next pass: whether a
  caller hits an `envoy: error:` from an argv form 0.14 accepted (a one-dash
  long option, `-v`), and whether agents read `envoy run --help` before a
  first dispatch or stop at `envoy -h`.
- **2026-11-17 — GPT-6.2 Astra and Sol, read on codex-cli 0.169.0.** Codex's
  model catalog lists `gpt-6.2-astra` (built-in effort `low`, where
  `gpt-6-astra`'s was `medium`; 272k context) and `gpt-6.2-sol` (`low`; 500k),
  both on `low` through `ultra`, which the codex effort list already held. The
  flags the driver passes are all in 0.169.0's `exec` and `exec resume` help.
  One live turn on `codex:gpt-6.2-astra:high` (a two-line prompt) ended ok in
  5 s: `thread.started`, two `item.completed` items of type `error` carrying
  codex's warning that it ignores three keys in the user config,
  `turn.started`, the message, and `turn.completed`, whose usage gained
  `cache_write_input_tokens`; the error items moved nothing, as they should.
  An omitted effort now means `low` wherever a config sets none, so the skills
  keep naming it. What stands (0.15.1): the engine still names no model; the
  run help, the missing-voice refusal and the pins name `gpt-6.2-astra` and
  `gpt-6.2-sol` as the skills now dispatch, and a dotted fan-out
  member, `codex-gpt-6.2-astra`, continues by `@<job>/<member>` in the pins.
  Compare next pass: whether a 6.2 codex turn is refused under OpenAI's
  tighter cyber safeguards, and what its stream shows, since only claude's
  refusals are recorded as `provider_refusal`.
- **2026-11-17 — agy joins as a third provider, read on Antigravity CLI
  1.5.10.** Sixteen spikes on Gemini 4 Carbon settled the driver. The prompt
  rides stdin with no `-p`, which takes its prompt as a value (`-p=-` sends a
  literal "-"), under `--output-format stream-json`: `init` names the
  conversation, `step_update`s carry the user's input, tools, text deltas and
  each model step's usage, and one `result` ends the turn. `--model
  gemini-4-carbon --effort high` is Carbon (High); the model alone runs
  Medium, and agy refuses a model or an effort it lacks before any
  conversation exists. Four traps the driver covers: a prompt starting with
  `/` is a slash command (`/model` answered SUCCESS with no turn) unless
  `--disable-slash-commands`; a `--conversation` agy cannot find starts a new
  one with exit 0 and only a stderr warning (`session_not_continued`); a stop
  comes back as an ERROR result, `finished_reason` `interrupted`, which is the
  stop and not a verdict; and `result.usage` counts the whole conversation, so
  a resumed turn sums its own steps (a fresh turn's steps, 8825 + 2049 input,
  matched its result's 10874). A turn stopped after its `user_input` step kept
  the prompt: a resume answered what had been asked. agy has no system-prompt
  flag; the AGENTS.md at the root of an `--add-dir` folder loads as a user
  rule (input 8.8k → 9.1k tokens), where `--agent` replaced the default prompt
  (3.2k) and a SessionStart hook injected a conversation step. A rule never
  exercised was recalled on a resume without the folder. The transcript under
  `~/.gemini/antigravity-cli/brain/<id>/` names the model that answered
  (`gemini-4-carbon-high`); init names only the base model, and only for an
  explicit `--model`. Left unguarded, by proportion: agy silently cuts a
  prompt past 192,000 bytes and reports SUCCESS (759 prompts in the store,
  counted today, peak at 32 KB), and caps a rule file at 24,000 bytes
  (`VOICE.md` is 2.7 KB). Dogfood through the built binary: a Carbon turn on
  the consult rules, its continuation and a stopped turn recorded `ok`, `ok`
  and `interrupted`, each with the rule obeyed and the model reported. What
  stands (0.16.0): the `agy` driver in `internal/provider`. Compare next
  pass: what a quota or network failure looks like in the stream (only a
  `--print-timeout` stop has shown `AGY_ERROR` on stderr with exit 3), whether
  the rule survives a compaction, and whether any brief nears 192 KB.
- **2026-12-11 — GPT-6.3 Astra needs codex-cli 0.177.1.** One `codex exec -m
  gpt-6.3-astra` turn per version on a ChatGPT login: 0.169.0, 0.172.0,
  0.175.0, 0.176.0 and 0.177.0 fail with "model is not supported when using
  Codex with a ChatGPT account", and 0.177.1 answers on the same login, so the
  words blame the account where the client is too old. One live envoy turn on
  `codex:gpt-6.3-astra:high` ended ok on 0.177.1. What stands (0.16.2): the
  engine still names no model; the run help, the missing-voice refusal and the
  pins name `gpt-6.3-astra` as the skills now dispatch.
- **2026-12-21 — `opus` follows the client, and an exact id outruns it.** One
  bare `claude -p` turn each (not through envoy): Claude Code 2.1.354 runs
  `opus` as `claude-opus-5-6`; 2.1.353 runs `opus` as `claude-opus-5-5` but
  answers `--model claude-opus-5-6`, printing `unrecognized_model` on stderr
  with exit 0. On 2.1.354 one account's first launch still resolved `opus` to
  5.5, and the next to 5.6. What stands (0.16.2): the skills dispatch the exact
  id, the engine names no model, and the pins name `claude-opus-5-6`.
- **2026-12-21 — a changed rules file cost the new reader its rules.** The
  review skill continues the consultant and starts a fresh reader in one job,
  with one `--instructions-file`. When that file had changed since the
  consult, the engine refused the whole roster, and the skill's way past it
  was to drop the flag, which started the fresh reader with none: its record
  carries no `instructionsSha256` (`planner-connects-from-files-d261aa16`,
  `review-r1`, 20:41 UTC, half an hour after the file changed). It read the
  file only because its prompt said to. Six such refusals from 2026-11-16 to
  2026-12-21, all on mini2, in a search of all three machines' transcripts. Store, mini2, since
  2026-12-01: 110 of 711 rounds mix new and continued conversations, 108 of
  them reviews. The reason for the refusal holds for the continued
  conversation alone. What stands (0.16.3): the file goes to the conversations
  the roster starts, a `note:` names each continued one it differs from, and a
  roster that starts none is still refused. 0.16.4 rewords the note, which
  told the caller to change prompts already sent. Compare next pass: whether a
  caller acts on the note when the new rules matter to the continued reader,
  and whether any round still drops the flag.
