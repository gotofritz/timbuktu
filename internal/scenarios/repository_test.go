//go:build openspec

package scenarios

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const root = "../.."

// Behind a build tag, because it needs the openspec command: `make scenarios`.
func TestRepository_everyScenarioHasATest(t *testing.T) {
	var list struct {
		Specs []struct {
			ID string `json:"id"`
		} `json:"specs"`
	}
	if err := json.Unmarshal(openspec(t, "list", "--specs"), &list); err != nil {
		t.Fatalf("openspec list: %v", err)
	}
	if len(list.Specs) == 0 {
		t.Fatal("openspec lists no spec")
	}
	var specs []Scenario
	for _, spec := range list.Specs {
		found, err := ParseSpec(spec.ID, openspec(t, "show", spec.ID, "--type", "spec", "--no-interactive"))
		if err != nil {
			t.Fatal(err)
		}
		specs = append(specs, found...)
	}
	refs, err := References(root)
	if err != nil {
		t.Fatal(err)
	}
	if problems := Check(specs, refs); len(problems) > 0 {
		t.Errorf("%d problems:\n%s", len(problems), strings.Join(problems, "\n"))
	}
	t.Logf("%d scenarios, %d references", len(specs), len(refs))
}

func openspec(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("openspec", append(args, "--json")...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "OPENSPEC_TELEMETRY=0")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		t.Fatal("openspec was not found: npm install -g @fission-ai/openspec@2.4.1")
	}
	if err != nil {
		t.Fatalf("openspec %s: %v", strings.Join(args, " "), err)
	}
	return out
}
