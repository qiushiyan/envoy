<!-- Shared standard. Source: https://github.com/qiushiyan/dotfiles/blob/main/docs/documentation-standards.md — copies are refreshed from it by skill-sync and a local edit is overwritten. To change a rule, propose the wording and its reason in this project's review; the source integrates it. -->

# Documentation standards

A doc's reader is a capable model about to change this repository. It reads
code readily, so a doc earns its place by giving it what the code cannot: why
the system is shaped this way and what must stay true. A sentence that a
behaviour-preserving refactor could make false describes the code, and the
code is its home.

A project's **bindings** (its handoff or update-docs skill, or its docs
index) name its live docs, its always-read files and their ceilings, its
evidence folders and any extra checks. A binding narrows a rule; it never
asks for what this standard gives to the code.

## What to document

- **Boundaries and owners**: which part owns a fact or a decision, and what
  crosses each seam and must hold there, never a tour of each hop.
- **Invariants**, each with what breaks and what guards it, or that nothing
  does.
- **Decisions**: what was chosen, what it beat and what would reopen it. A
  reason nobody gave is asked, never inferred.
- **Routes**: where a reader starts for a question, as a pointer to the file
  that owns the detail.
- **Runbooks**: ordered actions, exact commands, a checkable result.

Design docs hold what is true now, proposals unbuilt work and open questions,
and dated evidence files (`YYYY-MM-DD-name.md`) how a decision was reached,
each in its own doc. A shipped proposal's decisions move into the design doc;
the proposal then stays a dated record or, where the bindings say, leaves the
tree once nothing owes from it (git keeps it).

## What good docs look like

- **One home per meaning**; every other doc points at it, and every doc is
  reached from the index or an instruction file.
- **A cited number or heading is an address**: numbering never shifts, and a
  superseded entry keeps its number with a pointer to its successor.
- **Present tense, true at merge.** History lives in git and dated records:
  no "now", "no longer" or "added in #N". Unbuilt behaviour is called
  planned, and whether something serves is asked of the running system.
- **Rules, not code read aloud or looked up.** Name the owner and the rule
  in words, with the file that holds the detail. Constants, log fields, a
  function's steps, member lists, directory trees, config keys and command
  flags stay at their source; keep only what a lookup cannot reach.
- **No region every change writes**, such as a status page: each change's
  facts live in its own record.
- **Sized to the reader's question**: prose for an argument, a list for
  independent entries, a table only where rows are compared, a fenced block
  for anything run or grepped.
- **The always-read path** (the entry doc and instruction files) carries the
  vocabulary, boundaries and traps every session meets; the rest sits behind
  a pointer that says when to follow it.

<example type="avoid">
The bound is the driver's (SETTLE_BOUND_MS, 25 s; the master clamps it to [0.5, 30] s, and its own DEFAULT_SETTLE_BOUND_MS, 8 s, serves only a hand-made POST).
</example>

<example>
A settle that spends its whole bound reads as expired, never refused; the activation driver owns the bound.
</example>

## When a change touches the docs

A change earns a doc edit when it changed what a later change owes: a
boundary or owner moved, an invariant appeared, stopped holding or was found
unguarded, a decision was made or reversed, a route into the code moved. Look
in what the work learned that the diff does not show: the review findings
fixed, the guards added, what the person decided, what the first attempt got
wrong. Most changes do none of these, and the pass ends with no design-doc
edit; a record the bindings name is still written.

The edit follows the kind of change:

- **A sentence the change made false** gets the refactor test. One that
  described code is cut to the rule it carried, or deleted, never brought up
  to date. One that states an obligation the code now breaks is a regression
  or a changed design: ask which, never silently match either side.
- **Something was retired or removed:** live docs read as if it never
  existed. Its section, its vocabulary and every pointer to it go, and no
  sentence says it is gone. A fact that holds without it stays, stated on
  its own; a decision naming it as what was beaten stays only where someone
  would likely propose it again. Dated
  records stay, and a numbered entry keeps its number.
- **A subsystem that stands on its own was built or replaced:** it gets one
  doc as its home, new if none fits, and what other docs said about it
  becomes a pointer.
- **A boundary, invariant or decision was added or revised:** it goes in the
  section that owns it, rewritten so the section states the present design
  whole. An entry added beneath an older account leaves two accounts;
  numbered entries keep their numbers.

Then re-read each doc you touched from the top, as its next reader: one
current reference, with nothing that only makes sense to someone who watched
this change. Before committing, run `doc-check` (the update-docs skill's
script) on the bindings' live docs.

A production read a change still owes is one marker in that change's own
record, `**Closing read owed** (#PR) — ready when: <condition>. Read:
<predicate>.`, closed by a verdict comment on that PR; nothing keeps a list
of the open set.
