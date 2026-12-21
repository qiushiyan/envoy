# Records and collection

A job's records are the truth about it, and `collect` is how that truth
reaches the caller. This doc is why records hold facts rather than words, how
schema versions are handled, and why a collected block is shaped the way it is.
`internal/job` owns the record types (`meta.go`, `failure.go`, `group.go`,
`usage.go`) for writer and reader alike.

## Records hold facts; collect renders

`meta.json` carries what the turn was dispatched with and what the engine
observed, never a rendered command or prescription. Every `resume:`, retry and
`next:` line is rendered at collect time from those fields plus the directory
the record was read from, so:

- the identical retry repeats the dispatch it replaces — the same source
  conversation, the archived prompt, the spend cap, and for a turn that
  started its conversation the archived instructions, or the caller's own copy
  when the archive does not hold them — under a new name;
- the resume line can never disagree with what dispatch would accept
  (`docs/turn-lifecycle-and-recovery.md` § Continuation).

Why a turn did not deliver is recorded the same way. `failure` keeps the cause
and the provider's own words and code — absent when the provider gave none,
never a fallback the engine wrote — and `sessionLockConflict` keeps the lock
file's account of the turn holding the session; `internal/prose` words both
whenever the record is read. Storing the sentence is the alternative this
beats: a persisted command drifts with every wording or verb change and cannot
be repaired without a compatibility layer, and a lock refusal carries an
`envoy collect` command, so a stored one would go on prescribing a verb after
the verb changed.

The archive is what was sent: `prompt.md` is written from the one read that
feeds the provider's stdin, never from a second read of the caller's file, and
`instructions.md` from the standing-instructions text handed the driver —
claude reads that very file, and agy reads it through the link its rules
folder holds. The record keeps the instructions' digest
(`instructionsSha256`), which is what tells an archive that was lost or edited
from one that never existed: absence is no instructions, loss blocks the
conversation.

A record is also what makes a directory a job — `meta.json` for a turn,
`group.json` for a fan-out — so discovery keys on records, and a reserved name
released without one was never a job.

## Schema versions and the stamp

A record from another schema version is refused by name wherever its meaning
is read, never reinterpreted. The version is read before anything it governs,
so a field another schema shaped differently is refused as that schema, not as
a decode error.

The refusal stops short of naming. A name reads only a record's **stamp** —
for a turn `caller`, `status`, `collectedAt`, `runnerPid` and `runnerLock`
(`job.Stamp`), for a fan-out's manifest `caller`, `runnerPid` and `runnerLock`
(`job.GroupStamp`) — fields
whose meaning no schema has changed, so a schema bump leaves every reused name
in a store resolvable. A meta schema bump run against a real store showed what
the rule prevents: every Claude Code caller reusing a name was refused, and
`pending` listed every collected job as damaged (`EVIDENCE.md`, 2026-10-01).

Another version's job holds its name only while its own engine may still be
running it (`docs/naming-and-storage.md` § Name holds). `pending` reads the
same stamp: a live job is skipped, a collected one owes nothing, and an
uncollected one is listed as another version's, never as damage. A fan-out's
roster changed shape between group schemas and is not part of its stamp, so
once its runner is not provably live, `pending` judges another version's
fan-out by the records its member directories hold — and keeps listing one
whose directory cannot be listed, since that cannot show nothing is owed.

Only a replaced field moves a schema. An optional observation (`usage`,
`commandPrefix`, `runnerLock`) keeps the version: existing fields and continuation
eligibility keep their meaning, and readers treat an absent field as
unavailable. Bumping for an addition would refuse compatible jobs and force
callers to change their schema pins; the engine version (`envoy version`)
identifies feature availability.

A field whose absence means something moves the schema of the records that
carry it. A record with standing instructions is schema 11 — schema 10 with a
required `instructionsSha256` — because an engine that reads only 10 decodes it
without the digest: a collect writes it back that way, and the next
continuation runs without the instructions (`EVIDENCE.md`, 2026-10-11). This
engine reads both; a record without instructions stays 10, so an older engine
reads those as before and refuses an instructed one by name.

## Collection: delivery, not display

`collectedAt` means one thing: *the return value reached a caller*. The stamp
marks a delivered deliverable — an ok turn's printed result body, or a non-ok
turn's full diagnostic block, whose status and recovery are its result. The
block is rendered in full, written, and stamped only after the write
succeeded. `--status-only`, `pending` and `envoy wait` never stamp, since they
read coordinates without delivering anything, and neither does a collect of an
ok turn whose `result.md` will not read: the result stays owed and `pending`
keeps listing the job.

Everything a block says is read before a line of it is written: a turn's
processes are probed once, an abandoned turn is reconciled on that one
observation, and a fan-out's header is derived from the members its sections
describe, so no part of a block describes a different reading than another.

`pending` lists what a caller may still be owed: an uncollected terminal job, a
record that will not read, a turn whose runner is gone, and a job still
running — the last only to a caller that could have been waiting on it, the
same caller or either side without an identity, as a name hold binds. Its
dispatch may have ended with a session, so it is listed with its wait and its
stop; anyone else's healthy turn is not theirs to wait on or collect.

The selection flags exist because the block is read by an agent whose context
the result body and the status preamble compete for. They select sections and
never soften the contract: `--result-only` on anything other than an ok turn
prints the full block, because a non-ok turn's status and next action *are*
its result, and silence in their place would manufacture a payload that does
not exist.

## The tiered block

**The block is tiered on a narrower question than status: did the payload
land?** Settings, token counts, context usage, prompt-state evidence, result
kind and log paths form the diagnostic tier. The standing-instructions archive
is a setting, held back with them, except when it does not supply the
record's text: then it prints whatever the tier, as the reason no `resume:` is
offered. A turn that reports ok *and*
whose `result.md` reads holds that tier back and prints what remains to act on
— coordinate, status, duration, follow-up commands, payload, next action.
Everything else prints the whole preamble, and `--status-only` prints it on
demand.

Note the asymmetry with the stamp: a non-ok turn's block *is* a delivered
deliverable and is stamped, yet it prints in full, because what it delivers is
the diagnosis. Keying the tier on status is wrong at both edges: an ok turn
whose `result.md` will not read is sent to `raw.log` by its own next line,
which needs the paths, and `--status-only` delivers nothing by construction.
Nothing is hidden either way, which is what makes the tiering safe: stdout is
the convenience view and the files are the truth.

Rejected, each a rule that would fire on the wrong cases (`EVIDENCE.md`,
2026-08-02):

- **Gating each log path on the recovery branch that names it.** The log
  streams are one affordance, and which one a branch emphasizes is not
  eligibility; per-branch rules buy one line on a job already in trouble at
  the price of a block whose shape no one can predict.
- **Printing the settings line when the provider's reported model differs
  from the requested one.** It looks like reporting a substitution, but `opus`
  against `claude-opus-5-6` is the provider's own alias resolution — the mapping
  this engine refuses to own — so inequality cannot tell resolution from
  substitution, and the exception would fire on the most ordinary dispatch
  there is.
- **A bare `session:` line beside a continuation.** The `resume:` command
  names the job whose records carry the session, so a bare id only invites
  hand-assembling a follow-up without the job's cwd and write intent.
  `session:` prints only when no `resume:` command is offered — a running
  turn, or one whose session may belong to another job.
