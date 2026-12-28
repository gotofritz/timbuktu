package cli_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/gotofritz/timbuktu/internal/cli"
)

// @openspec agent-context#no-knowledge-base
func TestContextCommand_prints(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"tbuk",
		"ingest",
		"ask",
		"search",
		"config",
		"template",
		"export",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("context output missing %q", want)
		}
	}
}

// @openspec agent-context#no-knowledge-base
func TestContextCommand_noConfigRequired(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)

	if err := runCLI("context"); err != nil {
		t.Fatalf("context failed without config: %v", err)
	}
}

// @openspec agent-context#no-knowledge-base
func TestContextCommand_inRootHelp(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"--help"})
	_ = cmd.Execute()
	if !strings.Contains(buf.String(), "context") {
		t.Error("root --help does not mention context command")
	}
}

// @openspec agent-context#flags
//
// `tbuk context` is what an agent reads before running anything, so every flag
// it advertises has to exist. Renaming a flag and leaving this text behind
// hands agents a command that fails with "unknown flag".
func TestContextCommand_advertisesOnlyRealFlags(t *testing.T) {
	var out bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context: %v", err)
	}

	byName := map[string]*cobra.Command{}
	for _, c := range cli.New().Commands() {
		byName[c.Name()] = c
	}

	// Lines look like: "tbuk import <archive>   restore … (--merge, --force-data)"
	// The second word is captured too, so a two-level command (session show,
	// import data) is checked against the subcommand that owns its flags.
	line := regexp.MustCompile(`(?m)^tbuk (\w+)(?: (\w+))?\b.*$`)
	flag := regexp.MustCompile(`--([a-z][a-z0-9-]*)`)
	checked := 0
	for _, m := range line.FindAllStringSubmatch(out.String(), -1) {
		sub, ok := byName[m[1]]
		if !ok {
			continue // not a command at all (a prose line that opens with "tbuk")
		}
		// The chain the flags may live on: the subcommand named, its parent, and
		// the root's persistent flags.
		chain := []*cobra.Command{sub}
		for _, c := range sub.Commands() {
			if c.Name() == m[2] {
				chain = append([]*cobra.Command{c}, chain...)
				break
			}
		}
		for _, f := range flag.FindAllStringSubmatch(m[0], -1) {
			name := f[1]
			// LocalFlags merges a command's own persistent flags; Flags does
			// not until it has parsed, which would hide a real mismatch on any
			// command that declares its flags persistently (import does).
			found := cli.New().PersistentFlags().Lookup(name) != nil
			for _, c := range chain {
				found = found || c.LocalFlags().Lookup(name) != nil
			}
			if found {
				checked++
				continue
			}
			t.Errorf("context advertises --%s for %q, which has no such flag", name, strings.TrimSpace(m[1]+" "+m[2]))
		}
	}
	if checked == 0 {
		t.Fatal("no flags were checked; the line pattern no longer matches the context text")
	}
}

// @openspec agent-context#what-it-covers
//
// The cheatsheet is what an agent reads before it runs anything, so the budget
// guard's knobs and its two warnings have to be in it (#141).
func TestContextCommand_documentsContextBudget(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"llm.context_tokens",
		"context_tokens",
		"compacted",
		"dropped",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("context output missing %q", want)
		}
	}
}

// @openspec agent-context#what-it-covers
//
// An agent that does not know condense exists cannot reach for it, and one that
// does not know it costs a second model call will reach for it everywhere
// (#159).
func TestContextCommand_documentsQueryPlanning(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"--rewrite",
		"condense",
		"could not condense",
		"retrieval.window_turns",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("context output missing %q", want)
		}
	}
}

// @openspec agent-context#what-it-covers
//
// Expansion multiplies the searches a question costs, so an agent primed with
// the cheatsheet has to find the knob, its default and its warning in it (#160).
func TestContextCommand_documentsQueryExpansion(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"--expand",
		"retrieval.expand",
		"could not expand the query",
		"off by default",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("context output missing %q", want)
		}
	}
}

// The cheatsheet writes every path as ~/.tbuk, which names nothing on Windows.
// An agent primed with it has to be told where the data root actually is there,
// or it will invent a path (#121).
func TestContextCommand_namesTheWindowsDataRoot(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"USERPROFILE", `\.tbuk`} {
		if !strings.Contains(out, want) {
			t.Errorf("context output missing %q", want)
		}
	}
}

// @openspec agent-context#what-it-covers
//
// The cheatsheet is what an agent reads before it runs anything, so the thread
// flags, the config knobs and the two errors peculiar to threads have to be in
// it (#157).
func TestContextCommand_documentsConversationThreads(t *testing.T) {
	var buf bytes.Buffer
	cmd := cli.New()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"context"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("context command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"--session",
		"--continue",
		"session.history_turns",
		"session.max_turns",
		"retrieval.rewrite",
		"scripts/add-sessions",
		"no conversation threads yet",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("context output missing %q", want)
		}
	}
}
