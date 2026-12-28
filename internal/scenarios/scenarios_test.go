package scenarios

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"A knowledge base":        "a-knowledge-base",
		"`--force` on a_b, twice": "force-on-a-b-twice",
		"Über 2 MiB!":             "über-2-mib",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReferences_readsCommentsOfTestFilesOnly(t *testing.T) {
	root := t.TempDir()
	const ref = "// @openspec ask#answered\n"
	for name, text := range map[string]string{
		"ask/ask_test.go": "package ask\n\n" + ref + "func TestAsk(t *testing.T) {}\n\n// see @openspec ask#not-one\n",
		"ask/ask.go":      ref,
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := References(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []Reference{{Name: "ask#answered", Where: "ask/ask_test.go:3"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("References = %v, want %v", got, want)
	}
}

func TestReferences_missingFolder(t *testing.T) {
	if _, err := References(filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Error("want an error for a folder that is not there")
	}
}

func TestParseSpec(t *testing.T) {
	got, err := ParseSpec("ask", []byte(`{"requirements":[
		{"name":"Answers","scenarios":[{"name":"Answered"},{"name":"No match"}]},
		{"name":"Sources","scenarios":[{"name":"Listed"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Scenario{{"ask", "Answers", "Answered"}, {"ask", "Answers", "No match"}, {"ask", "Sources", "Listed"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseSpec = %v, want %v", got, want)
	}
	if _, err := ParseSpec("ask", []byte("no")); err == nil {
		t.Error("want an error for an answer that is not JSON")
	}
}

func TestCheck_everythingTested(t *testing.T) {
	specs := []Scenario{{"ask", "Answers", "Answered"}, {"ask", "Sources", "Listed"}}
	refs := []Reference{{"ask#answered", "a:1"}, {"ask#answers#answered", "b:1"}, {"ask#listed", "a:2"}}
	if got := Check(specs, refs); len(got) != 0 {
		t.Errorf("Check = %q, want no problem", got)
	}
}

func TestCheck_namesEveryProblem(t *testing.T) {
	specs := []Scenario{
		{"ask", "Answers", "Answered"},
		{"ask", "Answers", "Empty"},
		{"ask", "Sources", "Empty"},
		{"ask", "Sources", "Listed"},
		{"ask", "Answers", "Answered"},
	}
	refs := []Reference{
		{"ask#answered", "a:1"},
		{"ask#gone", "a:2"},
		{"ask#empty", "a:3"},
		{"ask", "a:4"},
		{"ask#answers#empty", "a:5"},
	}
	want := []string{
		"ask#answers#answered: scenario named twice in its requirement",
		"ask#gone (a:2): no such scenario",
		"ask#empty (a:3): ambiguous, add the requirement: ask#answers#empty or ask#sources#empty",
		"ask (a:4): not <area>#[<requirement>#]<scenario>",
		"ask: Empty: no test (// @openspec ask#sources#empty)",
		"ask: Listed: no test (// @openspec ask#listed)",
	}
	if got := Check(specs, refs); !reflect.DeepEqual(got, want) {
		t.Errorf("Check =\n%q\nwant\n%q", got, want)
	}
}
