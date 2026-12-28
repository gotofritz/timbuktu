// Package scenarios matches the scenarios of openspec/specs to the tests that
// name them. It is a check of this repository, and no part of tbuk.
//
// A test covers a scenario with a comment above it, the requirement needed only
// when two requirements of an area share the scenario's name:
//
//	// @openspec <area>#<scenario>
//	// @openspec <area>#<requirement>#<scenario>
package scenarios

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const form = "<area>#[<requirement>#]<scenario>"

var (
	notWord   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	reference = regexp.MustCompile(`^\s*//\s*@openspec\s+(\S+)\s*$`)
)

// Slug is text in lower case, with one hyphen for every run of characters that
// are not letters or digits.
func Slug(text string) string {
	return strings.Trim(notWord.ReplaceAllString(strings.ToLower(text), "-"), "-")
}

// Scenario is one scenario of one requirement of one area.
type Scenario struct{ Area, Requirement, Name string }

func (s Scenario) full() string {
	return s.Area + "#" + Slug(s.Requirement) + "#" + Slug(s.Name)
}

func (s Scenario) short() string { return s.Area + "#" + Slug(s.Name) }

// Reference is an @openspec comment, and the file and line it is on.
type Reference struct{ Name, Where string }

// ParseSpec reads the scenarios in the answer of `openspec show <area> --json`.
func ParseSpec(area string, answer []byte) ([]Scenario, error) {
	var spec struct {
		Requirements []struct {
			Name      string `json:"name"`
			Scenarios []struct {
				Name string `json:"name"`
			} `json:"scenarios"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal(answer, &spec); err != nil {
		return nil, fmt.Errorf("read the spec %s: %w", area, err)
	}
	var found []Scenario
	for _, r := range spec.Requirements {
		for _, s := range r.Scenarios {
			found = append(found, Scenario{area, r.Name, s.Name})
		}
	}
	return found, nil
}

// References finds every @openspec comment in the _test.go files under root.
func References(root string) ([]Reference, error) {
	var found []Reference
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(text), "\n") {
			if m := reference.FindStringSubmatch(line); m != nil {
				found = append(found, Reference{m[1], fmt.Sprintf("%s:%d", filepath.ToSlash(rel), i+1)})
			}
		}
		return nil
	})
	return found, err
}

// Check says what is wrong: scenarios named twice, references that do not
// resolve to one scenario, and scenarios with no test.
func Check(specs []Scenario, refs []Reference) []string {
	var problems []string
	var unique []Scenario
	count := map[Scenario]int{}
	byName := map[string][]Scenario{}
	for _, s := range specs {
		count[s]++
		switch count[s] {
		case 1:
			unique = append(unique, s)
			byName[s.full()] = append(byName[s.full()], s)
			byName[s.short()] = append(byName[s.short()], s)
		case 2:
			problems = append(problems, s.full()+": scenario named twice in its requirement")
		}
	}

	tested := map[Scenario]bool{}
	for _, ref := range refs {
		matches := byName[ref.Name]
		parts := strings.Count(ref.Name, "#") + 1
		switch {
		case parts < 2 || parts > 3:
			problems = append(problems, fmt.Sprintf("%s (%s): not %s", ref.Name, ref.Where, form))
		case len(matches) == 0:
			problems = append(problems, fmt.Sprintf("%s (%s): no such scenario", ref.Name, ref.Where))
		case len(matches) > 1:
			names := make([]string, len(matches))
			for i, s := range matches {
				names[i] = s.full()
			}
			problems = append(problems, fmt.Sprintf("%s (%s): ambiguous, add the requirement: %s",
				ref.Name, ref.Where, strings.Join(names, " or ")))
		default:
			tested[matches[0]] = true
		}
	}

	for _, s := range unique {
		if tested[s] {
			continue
		}
		name := s.short()
		if len(byName[name]) > 1 {
			name = s.full()
		}
		problems = append(problems, fmt.Sprintf("%s: %s: no test (// @openspec %s)", s.Area, s.Name, name))
	}
	return problems
}
