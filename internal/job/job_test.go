package job

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// A record's timestamps are UTC whatever zone the engine runs in, so two
// records written in different zones compare as instants.
func TestISORendersTheUTCInstant(t *testing.T) {
	zoned := time.Date(2026, 7, 25, 11, 30, 0, 123_000_000, time.FixedZone("UTC+1", 3600))
	if got := ISO(zoned); got != "2026-07-25T10:30:00.123Z" {
		t.Fatalf("ISO = %q, want the UTC instant", got)
	}
}

// A record is replaced, never rewritten in place: a reader holding the old
// file keeps reading the old bytes, and none of the write's temp files stay
// in the job directory.
func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "meta.json")
	if err := WriteFileAtomic(p, []byte("one")); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(p, []byte("two")); err != nil {
		t.Fatal(err)
	}
	if after, err := os.Stat(p); err != nil || os.SameFile(before, after) {
		t.Fatalf("the path must name a new file after the write, not the old one rewritten (%v)", err)
	}
	data, _ := os.ReadFile(p)
	if string(data) != "two" {
		t.Fatalf("content = %q", data)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("temp files must not survive, dir has %d entries", len(entries))
	}
}

// A bare name is an address in the invoking project's store, the same from
// any directory of the project, spelled exactly as given; a path is taken as
// given. Where the store lives is tests/names_test.go's.
func TestResolveRefNamesLandInTheCentralStore(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	run(t, repo, "git", "init", "-q")
	subdir := filepath.Join(repo, "pkg", "inner")
	os.MkdirAll(subdir, 0o755)

	dir, err := ResolveName("review-r1", repo)
	if err != nil {
		t.Fatal(err)
	}
	// A reference reads the same name, and reaches a fan-out's member.
	if ref, _ := resolveDir("review-r1", repo, ""); ref != dir {
		t.Fatalf("ResolveRef = %q, want %q", ref, dir)
	}
	if ref, _ := resolveDir("review-r1/codex", repo, ""); ref != filepath.Join(dir, "codex") {
		t.Fatalf("member ref = %q", ref)
	}
	if _, err := ResolveName("review-r1/codex", repo); err == nil {
		t.Fatal("a new job's name is one segment")
	}
	// The name round-trips exactly: no lowercasing, no slugging.
	if d, _ := ResolveName("Review.R1_x", repo); filepath.Base(d) != "Review.R1_x" {
		t.Fatalf("name was rewritten: %q", d)
	}
	// A subdirectory dispatch belongs to the same project store.
	if sub, _ := ResolveName("review-r1", subdir); sub != dir {
		t.Fatalf("subdir resolves %q, want %q", sub, dir)
	}
	// A path is a path.
	if p, _ := resolveDir("./jobs/x", repo, ""); !filepath.IsAbs(p) || filepath.Base(p) != "x" {
		t.Fatalf("path ref = %q", p)
	}
	for _, bad := range []string{"", "-lead", "a b", "a/b/../c!"} {
		if _, err := ResolveRef(bad, repo, ""); err == nil {
			t.Fatalf("ResolveRef(%q) must refuse", bad)
		}
	}
}

// A directory is reserved once. Reserving it twice — from two dispatches racing
// for the same name, or one re-run — must succeed exactly once, and creation
// itself is the check: a stat-then-create window loses this race.
func TestReserveIsAtomicAndRefusesAnExistingName(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "proj", "review-r1")

	const n = 8
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { errs[i] = Reserve(dir) })
	}
	wg.Wait()
	won := 0
	for i := range n {
		switch {
		case errs[i] == nil:
			won++
		case !errors.Is(errs[i], ErrJobExists):
			t.Fatalf("reserve %d: %v", i, errs[i])
		}
	}
	if won != 1 {
		t.Fatalf("%d reservations won, want exactly 1", won)
	}
	if err := Reserve(dir); !errors.Is(err, ErrJobExists) {
		t.Fatalf("second reservation = %v, want ErrJobExists", err)
	}
}

// A name addresses its highest generation, and only the spelling
// GenerationDir writes counts as one: a caller-named neighbour, a file, or a
// look-alike suffix never captures the name.
func TestResolveFindsTheHighestGeneration(t *testing.T) {
	base := t.TempDir()
	if a, _ := Resolve(base, "review-r1", ""); a.Newest != 0 || a.Dir != filepath.Join(base, "review-r1") {
		t.Fatalf("free name = %+v, want the bare name at generation 0", a)
	}
	for _, d := range []string{"review-r1", "review-r1+2", "review-r1+10", "review-r1b", "review-r1+x", "review-r10+40"} {
		if err := os.Mkdir(filepath.Join(base, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "review-r1+99"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if a, _ := Resolve(base, "review-r1", ""); a.Newest != 10 || a.Dir != filepath.Join(base, "review-r1+10") {
		t.Fatalf("Resolve = %+v, want review-r1+10 gen 10", a)
	}
	if got := GenerationDir(base, "review-r1", 11); got != filepath.Join(base, "review-r1+11") {
		t.Fatalf("GenerationDir = %q", got)
	}
	// The bare directory is not what makes later generations findable: a
	// name whose first job was cleaned away still means its newest one.
	if err := os.Remove(filepath.Join(base, "review-r1")); err != nil {
		t.Fatal(err)
	}
	if a, _ := Resolve(base, "review-r1", ""); a.Newest != 10 || a.Dir != filepath.Join(base, "review-r1+10") {
		t.Fatalf("Resolve without generation 1 = %+v, want review-r1+10 gen 10", a)
	}
	// A look-alike suffix is somebody else's directory even where it would be
	// the highest number in the store.
	for _, lookalikes := range [][]string{{"review-r1", "review-r1+02"}, {"review-r1+1"}} {
		store := t.TempDir()
		for _, d := range lookalikes {
			if err := os.Mkdir(filepath.Join(store, d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		want := len(lookalikes) - 1 // the bare name, when present, is generation 1
		if a, _ := Resolve(store, "review-r1", ""); a.Newest != want {
			t.Errorf("store %v: Newest = %d, want %d", lookalikes, a.Newest, want)
		}
	}
	// A generation is reachable by path only: no caller can name one.
	if _, err := ResolveName("review-r1+2", base); err == nil {
		t.Fatal("a generation must not be a valid job name")
	}
}

// A name means the caller's own newest generation; a caller with none, or
// with no identity, reads the newest of anyone's. A fan-out is attributed by
// its manifest, a turn by its record, and a directory that cannot say whose
// it is belongs to no caller.
func TestResolveScopesANameToItsCaller(t *testing.T) {
	base := t.TempDir()
	turn := func(gen int, caller string) {
		dir := GenerationDir(base, "consult-r1", gen)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		m := &Meta{SchemaVersion: MetaSchemaVersion, Status: StatusOK, Provider: "codex"}
		if caller != "" {
			m.Caller = new(caller)
		}
		if err := m.WriteFile(Workspace{Dir: dir}.MetaPath()); err != nil {
			t.Fatal(err)
		}
	}
	turn(1, "a")
	turn(2, "b")
	turn(3, "a")
	turn(4, "")
	fan := GenerationDir(base, "consult-r1", 5)
	if err := os.MkdirAll(fan, 0o755); err != nil {
		t.Fatal(err)
	}
	g := &Group{SchemaVersion: GroupSchemaVersion, Members: []string{"codex"}, Caller: new("b")}
	if err := g.WriteFile(GroupWorkspace{Dir: fan}.GroupPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(GenerationDir(base, "consult-r1", 6), 0o755); err != nil { // reserved, no record yet
		t.Fatal(err)
	}

	for caller, want := range map[string]int{"a": 3, "b": 5, "c": 6, "": 6} {
		addr, err := Resolve(base, "consult-r1", caller)
		if err != nil || addr.Dir != GenerationDir(base, "consult-r1", want) || addr.Newest != 6 {
			t.Errorf("Resolve for caller %q = %+v (%v), want generation %d of 6", caller, addr, err, want)
		}
	}
}

// A name falls back exactly when a caller with an identity owns no
// generation of it and someone else's exists; the resolver reports that,
// with the owner it read, so nothing downstream re-derives it.
func TestResolveRefReportsAFallback(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	first, _ := ResolveName("consult-r1", repo)
	if err := os.MkdirAll(first, 0o755); err != nil {
		t.Fatal(err)
	}
	m := &Meta{SchemaVersion: MetaSchemaVersion, Status: StatusOK, Provider: "codex", Caller: new("session-a")}
	if err := m.WriteFile(Workspace{Dir: first}.MetaPath()); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		arg, caller string
		fellBack    bool
		owner       string
	}{
		{"consult-r1", "session-a", false, "session-a"},
		{"consult-r1", "session-b", true, "session-a"},
		{"consult-r1/codex", "session-b", true, "session-a"},
		{"consult-r1", "", false, ""},
		{first, "session-b", false, ""},
		{"never-dispatched", "session-b", false, ""},
	}
	for _, c := range cases {
		ref, err := ResolveRef(c.arg, repo, c.caller)
		if err != nil || ref.FellBack != c.fellBack || (c.fellBack && ref.Owner != c.owner) {
			t.Errorf("ResolveRef(%q) for %q = %+v (%v), want fellBack=%v owner=%q", c.arg, c.caller, ref, err, c.fellBack, c.owner)
		}
	}
}

func TestProjectSlugDistinguishesSameName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	parentA, parentB := t.TempDir(), t.TempDir()
	a := filepath.Join(parentA, "myproj")
	b := filepath.Join(parentB, "myproj")
	os.MkdirAll(a, 0o755)
	os.MkdirAll(b, 0o755)

	slugA, slugB := ProjectSlug(a), ProjectSlug(b)
	if !strings.HasPrefix(slugA, "myproj-") || !strings.HasPrefix(slugB, "myproj-") {
		t.Fatalf("slugs must lead with the basename: %q %q", slugA, slugB)
	}
	if slugA == slugB {
		t.Fatal("same-named projects at different paths must not share a store")
	}
	// A symlinked spelling of the same project is the same store.
	link := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(a, link); err != nil {
		t.Fatal(err)
	}
	if ProjectSlug(link) != slugA {
		t.Fatalf("a symlinked spelling = %q, want %q", ProjectSlug(link), slugA)
	}
}

func TestWorkspacePrepareAndProgress(t *testing.T) {
	dir := t.TempDir()
	ws := Workspace{Dir: dir}
	if err := ws.Prepare([]byte("do the thing"), ""); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(ws.PromptPath())
	if string(data) != "do the thing" {
		t.Fatalf("prompt copy = %q", data)
	}

	pl := ws.Progress()
	pl.Append("starting", KV{K: "provider", V: "codex"}, KV{K: "skipme", V: nil}, KV{K: "note", V: "two words"})
	line, _ := os.ReadFile(ws.ProgressLogPath())
	re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z state=starting provider=codex note=two_words\n$`)
	if !re.Match(line) {
		t.Fatalf("progress line = %q", line)
	}
}

// A record round-trips, and a record from another engine version is refused
// by name rather than read as if its fields meant what this engine's do.
func TestMetaRoundTripAndSchemaRefusal(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "meta.json")
	m := &Meta{SchemaVersion: MetaSchemaVersion, Status: StatusOK, Provider: "codex", PromptState: PromptAccepted, ResultKind: ResultFinal}
	if err := m.WriteFile(p); err != nil {
		t.Fatal(err)
	}
	got, err := ReadMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusOK || got.Provider != "codex" || got.CollectedAt != nil {
		t.Fatalf("round trip = %+v", got)
	}
	if got.ReconciledAt != nil {
		t.Fatal("reconciledAt must stay absent until reconciliation")
	}
	data, _ := os.ReadFile(p)
	if strings.Contains(string(data), "reconciledAt") {
		t.Fatal("reconciledAt must be omitted when unset")
	}
	if err := os.WriteFile(p, []byte(`{"schemaVersion":8,"status":"ok","provider":"codex"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadMeta(dir); err == nil || !strings.Contains(err.Error(), "schema 8") {
		t.Fatalf("another schema must be refused by name, got %v", err)
	}
}

// A record's bytes are read by the steward, by other engines and by a person:
// what never happened is absent, what is recorded as empty is not, a list
// never filled is null, and words that are not UTF-8 do not stop the write.
func TestARecordsBytes(t *testing.T) {
	said := "caf\xe9\u2028x"
	group, err := (&Group{SchemaVersion: GroupSchemaVersion, Caller: new("")}).Marshal()
	if want := `{
  "schemaVersion": 2,
  "startedAt": "",
  "cwd": "",
  "timeoutMin": 0,
  "gitBaseline": null,
  "members": null,
  "caller": ""
}
`; err != nil || string(group) != want {
		t.Errorf("group.json = %s, %v; want %s", group, err, want)
	}
	meta, err := (&Meta{
		Caller: new(""), ResumedFrom: new(""), InstructionsSha256: new(""), ResidualCleanupStartedAt: new(""), ReconciledAt: new(""),
		Failure:             &Failure{Cause: CauseSpawnFailed, Message: new(""), Code: new(""), LastErrorEvent: new(""), StderrTail: []string{said}},
		SessionLockConflict: &LockConflict{SessionID: "s", Error: new("")},
	}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"caller": ""`, `"resumedFrom": ""`, `"instructionsSha256": ""`, `"residualCleanupStartedAt": ""`, `"reconciledAt": ""`,
		`"message": ""`, `"code": ""`, `"lastErrorEvent": ""`, `"error": ""`,
		`"providerArgv": null`, `"caf` + "\ufffd" + `\u2028x"`,
	} {
		if !strings.Contains(string(meta), want) {
			t.Errorf("meta.json lacks %s:\n%s", want, meta)
		}
	}
	if strings.Contains(string(meta), "runnerLock") {
		t.Errorf("a runner that held no claim must record none:\n%s", meta)
	}
}

func run(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

// resolveDir is ResolveRef's directory, for tests about where a name lands.
func resolveDir(arg, cwd, caller string) (string, error) {
	ref, err := ResolveRef(arg, cwd, caller)
	return ref.Dir, err
}

// A turn's standing instructions are archived from the text it was sent, and
// read back only as what its record names: a record without a digest had
// none, and one whose archive was lost or edited is a problem, never an empty
// text a continuation would carry on as "no instructions".
func TestInstructionsArchiveIsReadAgainstItsRecord(t *testing.T) {
	ws := Workspace{Dir: t.TempDir()}
	if err := ws.Prepare([]byte("the turn"), "stay read-only\n"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(ws.InstructionsPath()); string(data) != "stay read-only\n" {
		t.Fatalf("instructions.md = %q", data)
	}
	recorded := &Meta{InstructionsSha256: new(Digest("stay read-only\n"))}
	if text, problem := ReadInstructions(ws.Dir, recorded); text != "stay read-only\n" || problem != "" {
		t.Fatalf("intact archive = %q, %q", text, problem)
	}
	if text, problem := ReadInstructions(ws.Dir, &Meta{}); text != "" || problem != "" {
		t.Fatalf("a record without a digest had none: %q, %q", text, problem)
	}

	if err := os.WriteFile(ws.InstructionsPath(), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, problem := ReadInstructions(ws.Dir, recorded); problem != InstructionsChanged {
		t.Fatalf("edited archive problem = %q, want %q", problem, InstructionsChanged)
	}
	if err := os.Remove(ws.InstructionsPath()); err != nil {
		t.Fatal(err)
	}
	if _, problem := ReadInstructions(ws.Dir, recorded); problem != InstructionsMissing {
		t.Fatalf("lost archive problem = %q, want %q", problem, InstructionsMissing)
	}

	bare := Workspace{Dir: t.TempDir()}
	if err := bare.Prepare([]byte("the turn"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bare.InstructionsPath()); !os.IsNotExist(err) {
		t.Fatalf("a conversation without instructions archives none: %v", err)
	}
}

// Prompt state only gains proof. Every pair is listed, because the one move
// that must never happen — acceptance taken back — is the one that would send
// an accepted prompt again.
func TestPromptStateOnlyGainsProof(t *testing.T) {
	states := []string{PromptUnknown, PromptAccepted, PromptNotStarted}
	want := map[[2]string]string{
		{PromptUnknown, PromptUnknown}:       PromptUnknown,
		{PromptUnknown, PromptAccepted}:      PromptAccepted,
		{PromptUnknown, PromptNotStarted}:    PromptNotStarted,
		{PromptAccepted, PromptUnknown}:      PromptAccepted,
		{PromptAccepted, PromptAccepted}:     PromptAccepted,
		{PromptAccepted, PromptNotStarted}:   PromptAccepted,
		{PromptNotStarted, PromptUnknown}:    PromptNotStarted,
		{PromptNotStarted, PromptAccepted}:   PromptAccepted,
		{PromptNotStarted, PromptNotStarted}: PromptNotStarted,
	}
	for _, current := range states {
		for _, observed := range states {
			if got := AdvancePrompt(current, observed); got != want[[2]string{current, observed}] {
				t.Errorf("AdvancePrompt(%s, %s) = %s, want %s", current, observed, got, want[[2]string{current, observed}])
			}
		}
	}
}
