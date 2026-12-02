package heraut_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestPklBuiltinPackages asserts the real `pkl` CLI accepts and can package
// pkl/Builtins.pkl — MockRunner-style contract tests can't catch a Pkl syntax
// or type error the real tool would reject. Skips when pkl is not on PATH;
// runs in CI where mise installs it. See ADR-0029.
func TestPklBuiltinPackages(t *testing.T) {
	if _, err := exec.LookPath("pkl"); err != nil {
		t.Skip("pkl not on PATH")
	}

	outDir := t.TempDir()
	cmd := exec.Command("pkl", "project", "package", "pkl/",
		"--output-path", outDir+"/",
		"--skip-publish-check",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "real pkl must accept pkl/Builtins.pkl: %s", out)

	zipPath := filepath.Join(outDir, "heraut@0.0.0-dev.zip")
	require.FileExists(t, zipPath)
}

// TestPklBuiltinFitsHerautsOwnHk asserts a consumer config built on the hk version heraut's own
// .config/hk.pkl uses accepts commit_verify as a step. The step is typed against the Config.pkl of
// the builtin's own hk dependency, so a different hk major rejects it (ADR-0029).
func TestPklBuiltinFitsHerautsOwnHk(t *testing.T) {
	if _, err := exec.LookPath("pkl"); err != nil {
		t.Skip("pkl not on PATH")
	}

	own, err := os.ReadFile(filepath.Join(".config", "hk.pkl"))
	require.NoError(t, err)
	hk := regexp.MustCompile(`package://github\.com/jdx/hk/releases/download/v[0-9.]+/hk@[0-9.]+`).Find(own)
	require.NotNil(t, hk, ".config/hk.pkl amends a versioned hk package")

	builtin, err := filepath.Abs(filepath.Join("pkl", "PklProject"))
	require.NoError(t, err)

	dir := t.TempDir()
	project := fmt.Sprintf(`amends "pkl:Project"

dependencies {
  ["heraut"] = import(%q)
  ["hk"] {
    uri = %q
  }
}
`, builtin, hk)
	config := `amends "@hk/Config.pkl"

import "@heraut/Builtins.pkl" as HerautBuiltins

hooks {
  ["commit-msg"] {
    steps {
      ["heraut-commit-lint"] = HerautBuiltins.commit_verify
    }
  }
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "PklProject"), []byte(project), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hk.pkl"), []byte(config), 0o600))

	for _, args := range [][]string{{"project", "resolve"}, {"eval", "hk.pkl"}} {
		cmd := exec.Command("pkl", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "pkl %v: %s", args, out)
	}
}
