// These tests own the bytes and the relations of the sentences envoy
// addresses to its caller; the surfaces that print them assert only that they
// arrived (tests/integration_test.go).

package prose

import (
	"strings"
	"testing"
	"time"

	"github.com/qiushiyan/envoy/internal/job"
)

func TestContextUsage(t *testing.T) {
	for _, tc := range []struct {
		name string
		u    *job.Usage
		want string
	}{
		{"unsupported", nil, ""},
		{"unmeasured", job.NewUsage(), "context: no measurement yet"},
		{"live", &job.Usage{LatestContextTokens: new(int64(138000)), PeakContextTokens: new(int64(210000)), Responses: 1},
			"context: 138k, window unknown, peak 210k, 1 response"},
		{"settled", &job.Usage{Final: true, State: "settled", LatestContextTokens: new(int64(210000)), PeakContextTokens: new(int64(210000)), ContextWindowTokens: new(int64(1000000)), Responses: 58},
			"context: 210k of 1M (21%), peak 210k, 58 responses"},
		{"missing terminal", &job.Usage{Final: true, State: "incomplete", LatestContextTokens: new(int64(138000)), Issues: []string{"missing_terminal"}},
			"context: 138k, window unknown, 0 responses; incomplete (no terminal record)"},
		{"unattributed", &job.Usage{Issues: []string{"model_mismatch"}, UnexpectedModel: new("other\nmodel")},
			`context: no measurement yet; incomplete (unexpected model "other\nmodel")`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ContextUsage(tc.u); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A cap alone reads the same whether the provider worked until the deadline or
// went silent seconds after accepting the prompt, and those two turns want
// opposite follow-ups: one continues work, the other is addressed to a session
// that shows none. The engine records the difference, so the envelope must say
// it — without ever calling the turn hung, which the cap does not prove.
func TestTimeoutCarriesTheStreamItObserved(t *testing.T) {
	quiet := timedOut(30, "codex", job.StreamSample{Events: 2, LastEvent: "turn.started", QuietMs: (29*time.Minute + 58*time.Second).Milliseconds()})
	for _, want := range []string{
		"30-minute", "codex turn",
		"not evidence the provider hung",
		"the stream had been quiet for 29m, after 2 events (last: turn.started)",
	} {
		if !strings.Contains(quiet, want) {
			t.Fatalf("capped-and-quiet envelope %q is missing %q", quiet, want)
		}
	}

	busy := timedOut(60, "claude", job.StreamSample{Events: 431, LastEvent: "assistant", QuietMs: (3 * time.Second).Milliseconds()})
	if !strings.Contains(busy, "quiet for 3s, after 431 events (last: assistant)") {
		t.Fatalf("a turn still streaming at the cap must say so: %q", busy)
	}

	silent := timedOut(30, "codex", job.StreamSample{})
	if !strings.Contains(silent, "wrote nothing at all before the cap") {
		t.Fatalf("a turn with no events must say so plainly: %q", silent)
	}
	if strings.Contains(silent, "quiet for") {
		t.Fatalf("no output means no quiet interval to report: %q", silent)
	}

	// Bytes are not events. A provider that writes a diagnostic and then never
	// emits anything parseable did stream something, and "nothing at all"
	// there is simply false.
	noisy := timedOut(30, "codex", job.StreamSample{Bytes: 157})
	if !strings.Contains(noisy, "wrote 157 bytes before the cap but no event envoy could parse") {
		t.Fatalf("bytes without events must be reported as such: %q", noisy)
	}
	if strings.Contains(noisy, "nothing at all") {
		t.Fatalf("output arrived, so nothing-at-all is false: %q", noisy)
	}

	// The clause reports; it never concludes no work happened. That verdict
	// belongs to the recovery line, which prompt state governs.
	for _, envelope := range []string{quiet, busy, silent, noisy} {
		if strings.Contains(envelope, "no work") {
			t.Fatalf("the stream clause may not rule out work: %q", envelope)
		}
	}
	// The observation is evidence for the caller, never a verdict the engine
	// acts on: the cap stays a deadline, so no wording may call the turn hung.
	for _, envelope := range []string{quiet, busy, silent, noisy} {
		if strings.Contains(envelope, "stalled") || strings.Contains(envelope, "stuck") {
			t.Fatalf("the envelope must not diagnose a stall: %q", envelope)
		}
		if strings.Count(envelope, "hung") != strings.Count(envelope, "not evidence the provider hung") {
			t.Fatalf("the only mention of hanging may be the one ruling it out: %q", envelope)
		}
	}
}

// A re-dispatch repeats the dispatch it replaces. A continuation names its
// source again — a cold voice would start a different conversation — and
// every recorded CLI setting rides along, the spend cap included; a model that
// was omitted stays omitted.
func TestRedispatchRepeatsTheDispatch(t *testing.T) {
	warm := &job.Meta{Provider: "claude", Model: new("opus"), ResumedFrom: new("/jobs/consult-r1"),
		Cwd: "/repo", GitBaseline: new("abc123"), MaxBudgetUSD: new(0.25), TimeoutMin: 9}
	got := RedispatchCommand("/jobs/review", warm, "")
	for _, want := range []string{
		"envoy run <new-job-name>", "--with @'/jobs/consult-r1'", "--prompt-file '/jobs/review/prompt.md'",
		"--baseline abc123", "--cwd '/repo'", "--max-budget-usd 0.25", "--timeout-min 9",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("redispatch command %q is missing %q", got, want)
		}
	}
	if strings.Contains(got, "--with claude") {
		t.Fatalf("a continuation's retry must not become a cold voice: %q", got)
	}
	cold := &job.Meta{Provider: "codex", Effort: new("xhigh"), AllowWrite: true, TimeoutMin: 180}
	got = RedispatchCommand("/jobs/delegate", cold, "")
	for _, want := range []string{"--with codex::xhigh", "--allow-write", "--timeout-min 180"} {
		if !strings.Contains(got, want) {
			t.Fatalf("redispatch command %q is missing %q", got, want)
		}
	}
	if strings.Contains(got, "--max-budget-usd") || strings.Contains(got, "--baseline") {
		t.Fatalf("redispatch command invented a setting: %q", got)
	}
	if got := voiceSpec("codex", "", "high"); got != "codex::high" {
		t.Fatalf("effort without a model = %q, want the empty model slot kept", got)
	}
}

// A reported model is shown only beside a request it does not spell, and an
// omitted request always reads as the provider's own default.
func TestModelSettingShowsTheReportOnlyWhenItDiffers(t *testing.T) {
	cases := []struct{ requested, reported, want string }{
		{"", "", "(provider default)"},
		{"opus", "", "opus"},
		{"opus", "opus", "opus"},
		{"", "claude-opus-5", "(provider default, ran claude-opus-5)"},
		{"opus", "claude-opus-5", "opus (ran claude-opus-5)"},
	}
	for _, c := range cases {
		if got := ModelSetting(c.requested, c.reported); got != c.want {
			t.Errorf("ModelSetting(%q, %q) = %q, want %q", c.requested, c.reported, got, c.want)
		}
	}
}

// Every prompt state has to yield a prescription, and only "accepted" and
// "unknown" may offer the resume path: prescribing resume after a provider
// that never started sends the caller down a session that does not exist.
func TestRecoveryCoversEveryPromptState(t *testing.T) {
	const resume = "envoy run <new-job-name> --with @'/jobs/j1' --timeout-min 30 --prompt-file <your-follow-up.md>"
	const redispatch = "envoy run <new-job-name> --with claude --prompt-file '/jobs/j1/prompt.md' --timeout-min 30"
	cases := []struct {
		state          string
		wantResume     bool
		wantRedispatch bool
		wantPhrases    []string
	}{
		{job.PromptAccepted, true, false, []string{"accepted this prompt", "would repeat work"}},
		{job.PromptNotStarted, false, true, []string{"never started", "new job name", "keeps this record collectable by name"}},
		{job.PromptUnknown, true, false, []string{"unproven", "silence is not proof"}},
	}
	for _, c := range cases {
		got := Recovery(&job.Meta{PromptState: c.state}, resume, redispatch, "")
		if strings.TrimSpace(got) == "" {
			t.Fatalf("%s: no prescription", c.state)
		}
		if strings.Contains(got, resume) != c.wantResume {
			t.Fatalf("%s: resume offered = %v, want %v\n%s", c.state, !c.wantResume, c.wantResume, got)
		}
		if strings.Contains(got, redispatch) != c.wantRedispatch {
			t.Fatalf("%s: redispatch offered = %v, want %v\n%s", c.state, !c.wantRedispatch, c.wantRedispatch, got)
		}
		for _, phrase := range c.wantPhrases {
			if !strings.Contains(got, phrase) {
				t.Fatalf("%s: prescription is missing %q:\n%s", c.state, phrase, got)
			}
		}
	}

	// A cause-specific fix rides along with the prescription.
	if got := Recovery(&job.Meta{PromptState: job.PromptAccepted, Failure: &job.Failure{Cause: job.CauseBudgetCap}}, resume, redispatch, ""); !strings.Contains(got, "Raise the budget cap before continuing.") {
		t.Fatalf("remedy dropped: %s", got)
	}
	// Without a session, the prescriptions stay honest about what is possible.
	if got := Recovery(&job.Meta{PromptState: job.PromptUnknown}, "", "", ""); strings.Contains(got, "envoy run") {
		t.Fatalf("no session must mean no resume command: %s", got)
	}
}

// Every non-ok status carries what it rules in or out, so a caller acting on
// one word needs no table of envoy's statuses. This is where the gloss bytes
// are pinned; a surface that prints a status line asserts the status word.
func TestStatusLineGlossesEveryNonOKStatus(t *testing.T) {
	for status, want := range map[string]string{
		job.StatusOK:          "ok",
		job.StatusFailed:      "failed — the provider ran and reported a failure",
		job.StatusInfra:       "infra — envoy or the environment failed, not the model",
		job.StatusTimeout:     "timeout — the wall-clock cap elapsed, which is not evidence the provider hung",
		job.StatusInterrupted: "interrupted — a signal stopped the turn",
		job.StatusAbandoned:   "abandoned — the process ended without publishing a result",
	} {
		if got := StatusLine(status); got != want {
			t.Errorf("StatusLine(%s) = %q, want %q", status, got, want)
		}
	}
}

// A refusal names the classifier's category and reason and nothing to fix:
// the record does not hold what was matched, so a remedy would be a guess,
// and one aimed at the prompt would contradict the resume beside it. Its
// prescription is exactly the one its prompt state licenses.
func TestARefusalCarriesNoRemedy(t *testing.T) {
	const resume, redispatch = "RESUME", "REDISPATCH"
	refusal := &job.Failure{Cause: job.CauseProviderRefusal, Code: new("cyber"), Message: new("flagged")}
	for _, state := range []string{job.PromptAccepted, job.PromptNotStarted, job.PromptUnknown} {
		refused := Recovery(&job.Meta{Provider: "claude", PromptState: state, Failure: refusal}, resume, redispatch, "")
		plain := Recovery(&job.Meta{Provider: "claude", PromptState: state}, resume, redispatch, "")
		if refused != plain {
			t.Errorf("%s: a refusal changed the prescription:\n%s\nwant\n%s", state, refused, plain)
		}
	}
}

// A held session is refused with who holds it and the one safe step: a live
// holder is waited for and collected; a holder not provably live is inspected
// and never taken over, since its provider may still be running.
func TestSessionLockSaysWhoHoldsItAndTheOneSafeStep(t *testing.T) {
	holder := &job.LockHolder{Pid: 4242, StartedAt: "2026-10-01T00:00:00.000Z", Dir: "/jobs/j1"}
	for _, c := range []struct {
		name     string
		conflict job.LockConflict
		want     []string
		not      []string
	}{
		{"live holder", job.LockConflict{SessionID: "s1", Holder: holder, HolderLive: true},
			[]string{"session s1 already has a live turn", "pid 4242", "envoy wait '/jobs/j1'", "envoy collect '/jobs/j1'"},
			[]string{"Automatic takeover", "remove the stale lock"}},
		{"holder not provably live", job.LockConflict{SessionID: "s1", LockPath: "/locks/s1.lock", Holder: holder},
			[]string{"session s1 has an existing lock whose runner is not provably live (/locks/s1.lock)",
				"Automatic takeover is refused", "envoy collect '/jobs/j1'", "remove the stale lock and retry"},
			[]string{"already has a live turn", "envoy wait"}},
		{"unreadable lock file", job.LockConflict{SessionID: "s1", LockPath: "/locks/s1.lock"},
			[]string{"Automatic takeover is refused", "remove the stale lock and retry"},
			[]string{"envoy collect"}},
		{"a failure that was not a conflict", job.LockConflict{SessionID: "s1", Error: new("permission denied")},
			[]string{"permission denied"}, []string{"Automatic takeover", "envoy collect"}},
	} {
		got := SessionLock(&c.conflict)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q is missing %q", c.name, got, w)
			}
		}
		for _, n := range c.not {
			if strings.Contains(got, n) {
				t.Errorf("%s: %q must not say %q", c.name, got, n)
			}
		}
	}
}

// A fan-out's aggregate word has to carry how many results exist, because the
// caller acts on it before reading any member: "partial" that read like a
// failure would send it re-dispatching turns that already returned answers.
func TestFanStatusLineSaysHowManyResultsExist(t *testing.T) {
	cases := []struct {
		statuses []string
		status   string
		wants    []string
	}{
		{[]string{job.StatusOK, job.StatusOK}, FanOK, []string{"ok — all 2 turns returned a result"}},
		{[]string{job.StatusOK, job.StatusTimeout}, fanPartial,
			[]string{"partial — 1 of 2 turns returned a result", "their own status and next action below"}},
		{[]string{job.StatusTimeout, job.StatusFailed}, fanNoResult,
			[]string{"none of the 2 turns returned a result"}},
		{[]string{job.StatusRunning, job.StatusOK}, fanRunning,
			[]string{"1 of 2 turns have not finished", "nothing here is final yet"}},
		// A member that never published a status counts as one with no result;
		// claiming otherwise would license reading a result that is not there.
		{[]string{job.StatusOK, ""}, fanPartial, []string{"partial — 1 of 2 turns returned a result"}},
	}
	for _, c := range cases {
		if got := FanStatus(c.statuses); got != c.status {
			t.Errorf("FanStatus(%v) = %q, want %q", c.statuses, got, c.status)
		}
		line := FanStatusLine(c.statuses)
		for _, want := range c.wants {
			if !strings.Contains(line, want) {
				t.Errorf("FanStatusLine(%v) = %q, missing %q", c.statuses, line, want)
			}
		}
	}
}

// Members are independent turns, so the one thing a fan-out's closing line must
// never license is a group-wide re-dispatch: that would re-send a prompt other
// members already accepted.
func TestFanNextPrescribesPerMemberRecovery(t *testing.T) {
	mixed := FanNext("/jobs/g", []string{job.StatusOK, job.StatusTimeout})
	for _, want := range []string{
		"envoy collect '/jobs/g'",
		"licenses nothing about another",
		"re-dispatch or resume per member, never the whole fan-out",
	} {
		if !strings.Contains(mixed, want) {
			t.Errorf("FanNext for a partial fan-out %q is missing %q", mixed, want)
		}
	}
	none := FanNext("/jobs/g", []string{job.StatusTimeout, job.StatusInfra})
	if !strings.Contains(none, "prompt was accepted is what decides") {
		t.Errorf("FanNext with no results must name the prompt state as the discriminator, got %q", none)
	}
}

// Every refusal of a continuation must carry a runnable next step — the
// reader is an agent whose next move is a command, not a diagnosis — and may
// prescribe only what the blocker actually observed: a running job gets
// "wait", never a resume beside a possibly live turn.
func TestContinueVocabulary(t *testing.T) {
	if got, want := ContinueCommand("/jobs/consult", 30), "envoy run <new-job-name> --with @'/jobs/consult' --timeout-min 30 --prompt-file <your-follow-up.md>"; got != want {
		t.Fatalf("ContinueCommand = %q, want %q", got, want)
	}

	blocked := map[ResumeBlockerKind][]string{
		BlockerRunning:      {"still records status running", "one live turn at a time", "wait for it — envoy wait"},
		BlockerLockConflict: {"session-lock conflict", "may belong to another job"},
		BlockerNoSession:    {"never published a session id", "no conversation to continue", "fresh dispatch"},
	}
	for kind, wants := range blocked {
		got := ContinueBlocked("/jobs/j1", kind, "")
		for _, want := range append(wants, "--with @/jobs/j1", "envoy collect '/jobs/j1'") {
			if !strings.Contains(got, want) {
				t.Fatalf("%s: %q is missing %q", kind, got, want)
			}
		}
	}

	// A damaged archive's refusal ends in the repair, which is a command
	// either way: the copy from an intact earlier turn, or the new
	// conversation that starts over from the caller's own copy.
	m := &job.Meta{Provider: "claude", Model: new("opus"), InstructionsSha256: new("abc123")}
	fromSource := InstructionsRepair("/jobs/j2", m, "/jobs/j1/instructions.md")
	if want := "cp '/jobs/j1/instructions.md' '/jobs/j2/instructions.md'"; !strings.Contains(fromSource, want) {
		t.Fatalf("repair from an intact turn %q is missing %q", fromSource, want)
	}
	fresh := InstructionsRepair("/jobs/j2", m, "")
	for _, want := range []string{"sha256 is abc123",
		"envoy run <new-job-name> --with claude:opus --prompt-file <your-follow-up.md> --instructions-file <your-instructions.md>"} {
		if !strings.Contains(fresh, want) {
			t.Fatalf("repair with no intact turn %q is missing %q", fresh, want)
		}
	}
	// Starting over keeps everything else the job was dispatched with: the
	// tree, its write intent and anchor, the cap and the spend cap.
	budget := 0.25
	settled := &job.Meta{Provider: "claude", InstructionsSha256: new("abc123"), ResumedFrom: new("/jobs/j1"),
		Cwd: "/work tree", AllowWrite: true, GitBaseline: new("deadbeef"), TimeoutMin: 7, MaxBudgetUSD: &budget}
	over := InstructionsRepair("/jobs/j2", settled, "")
	for _, want := range []string{"--with claude --prompt-file <your-follow-up.md> --instructions-file <your-instructions.md>",
		"--allow-write", "--baseline deadbeef", "--cwd '/work tree'", "--max-budget-usd 0.25", "--timeout-min 7"} {
		if !strings.Contains(over, want) {
			t.Fatalf("start-over command %q is missing %q", over, want)
		}
	}
	if strings.Contains(over, "@") {
		t.Fatalf("starting over is a new conversation, never a continuation: %q", over)
	}
	for kind, want := range map[ResumeBlockerKind]string{
		BlockerInstructionsMissing: "/jobs/j2/instructions.md is missing or will not read",
		BlockerInstructionsChanged: "/jobs/j2/instructions.md no longer holds the text it was sent",
	} {
		got := ContinueBlocked("/jobs/j2", kind, fromSource)
		for _, w := range []string{"--with @/jobs/j2", want, "takes whatever that turn passed", fromSource} {
			if !strings.Contains(got, w) {
				t.Fatalf("%s: %q is missing %q", kind, got, w)
			}
		}
		line := FanResumeBlockerLine(FanMemberCandidate{Name: "codex", Dir: "/jobs/j2", Kind: kind, Repair: fromSource})
		for _, w := range []string{"member codex", want, fromSource} {
			if !strings.Contains(line, w) {
				t.Fatalf("%s member line %q is missing %q", kind, line, w)
			}
		}
	}

	// A fan-out reference beside other voices: copy-ready member voices for
	// the eligible members only, and the blocked one named as an observation.
	members := []FanMemberCandidate{
		{Name: "codex", Dir: "/jobs/fan/codex"},
		{Name: "claude-opus", Dir: "/jobs/fan/claude-opus", Kind: BlockerRunning},
	}
	mixed := GroupRefMustStandAlone("/jobs/fan", members)
	for _, want := range []string{"names a fan-out", "stands alone", "--with @'/jobs/fan/codex'  (codex)", "member claude-opus is still running"} {
		if !strings.Contains(mixed, want) {
			t.Fatalf("group-ref refusal %q is missing %q", mixed, want)
		}
	}
	if strings.Contains(mixed, "--with @'/jobs/fan/claude-opus'") {
		t.Fatalf("group-ref refusal must offer only eligible members: %q", mixed)
	}

	dup := DuplicateConversation("s1", "/jobs/a", "/jobs/b")
	for _, want := range []string{"same conversation twice", "session s1", "/jobs/a", "/jobs/b", "one live turn at a time"} {
		if !strings.Contains(dup, want) {
			t.Fatalf("duplicate-session refusal %q is missing %q", dup, want)
		}
	}

	kept := InstructionsKept([]string{"/jobs/a", "/jobs/b/codex"})
	if want := "--instructions-file went to the new conversations only. These continue on what they started with, instructions " +
		"that differ from it or none: @/jobs/a, @/jobs/b/codex. What they need from the file goes in their prompts."; kept != want {
		t.Fatalf("kept-instructions note = %q, want %q", kept, want)
	}
}

// A held name says nothing ran, that collecting the name reads the other job,
// and what frees it — with the collect command only where collecting is what
// frees it, and removal only of a directory seen to be empty.
func TestNameHeldSaysWhatHoldsTheNameAndWhatFreesIt(t *testing.T) {
	for _, c := range []struct {
		hold NameHold
		want []string
		not  []string
	}{
		{NameHold{Kind: HoldRunning}, []string{"which is still running", "do not dispatch it again: wait for it — envoy wait", "its own caller has collected it"}, []string{"envoy collect", "removing"}},
		{NameHold{Kind: HoldRunning, Member: "codex"}, []string{"whose member codex is still running"}, []string{"envoy collect"}},
		{NameHold{Kind: HoldOtherVersion}, []string{"which is still running under another envoy version", "frees once the envoy process running it has exited", "this envoy version cannot collect it"}, []string{"envoy collect", "its own caller has collected it", "removing"}},
		{NameHold{Kind: HoldUncollected}, []string{"has not been collected", "yours or its caller is gone", "envoy collect '/jobs/review-r1+2'"}, []string{"removing"}},
		{NameHold{Kind: HoldUnrecorded, Empty: true}, []string{"holds no record", "nothing here says which", "established that no envoy run owns", "still empty, removing it"}, []string{"envoy collect", "minute"}},
		{NameHold{Kind: HoldUnrecorded}, []string{"holds no record", "Read what that directory holds"}, []string{"envoy collect", "removing", "empty", "minute"}},
		{NameHold{Kind: HoldUnrecorded, Member: "codex"}, []string{"whose member codex has written no record", "may still be alive", "its own caller has collected it"}, []string{"envoy collect", "removing", "minute"}},
		{NameHold{Kind: HoldUnreadable}, []string{"cannot be read", "Inspect that directory"}, []string{"envoy collect", "removing"}},
	} {
		got := NameHeld("review-r1", "/jobs/review-r1+2", c.hold)
		// Only a job that can be read is described as readable: a directory
		// with no record, or an unreadable one, makes no claim about collect.
		readable := c.hold.Kind == HoldRunning || c.hold.Kind == HoldUncollected || c.hold.Member != ""
		if strings.Contains(got, "now reads an earlier job, not a new one") != readable {
			t.Fatalf("NameHeld(%+v) = %q: the collect claim must appear exactly when a job can be read", c.hold, got)
		}
		if strings.Contains(got, "reads that job") {
			t.Fatalf("NameHeld(%+v) = %q: the holder is not always what the name reads", c.hold, got)
		}
		for _, w := range append(c.want, "nothing was dispatched", "/jobs/review-r1+2", "review-r1-b") {
			if !strings.Contains(got, w) {
				t.Fatalf("NameHeld(%+v) = %q, missing %q", c.hold, got, w)
			}
		}
		for _, n := range c.not {
			if strings.Contains(got, n) {
				t.Fatalf("NameHeld(%+v) = %q, must not say %q", c.hold, got, n)
			}
		}
	}
}
