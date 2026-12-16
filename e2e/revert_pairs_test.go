package e2e_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/adaouat/heraut/e2e/harness"
)

const revertPairsCfg = semverCfgHead + "changelog:\n  output: CHANGELOG.md\n"

const semverCfgHead = `version: "1"
versioning:
  strategy: semver
  tag_prefix: "v"
  initial_version: "0.1.0"
  bump:
    mode: auto
`

// changeFile commits a real change, so that the commit can be reverted (harness commits are empty).
func changeFile(r *harness.Repo, file, msg string) string {
	r.WriteFile(file, msg+"\n")
	r.Git("add", file)
	r.Git("commit", "-q", "-m", msg)
	return r.Git("rev-parse", "HEAD")
}

func short(sha string) string { return sha[:7] }

func gitRevert(r *harness.Repo) string {
	r.Git("revert", "--no-edit", "HEAD")
	return r.Git("rev-parse", "HEAD")
}

func skillRevert(r *harness.Repo, sha, subject string) string {
	r.Git("revert", "--no-commit", sha)
	r.Git("commit", "-q", "-m", "revert: "+subject, "-m", "Refs: "+sha)
	return r.Git("rev-parse", "HEAD")
}

func TestRevertPairs_SameRelease(t *testing.T) {
	bin := harness.Binary(t)
	for _, tc := range []struct {
		name   string
		revert func(r *harness.Repo, sha string) string
	}{
		{"git revert", func(r *harness.Repo, _ string) string { return gitRevert(r) }},
		{"skill form with a Refs footer", func(r *harness.Repo, sha string) string {
			return skillRevert(r, sha, "feat: add flowers")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := harness.NewRepo(t)
			r.WriteConfig(revertPairsCfg)
			r.Commit("feat: first")
			r.Tag("v1.0.0")
			feat := changeFile(r, "flowers.txt", "feat: add flowers")
			rev := tc.revert(r, feat)
			r.Commit("fix: water")

			next := r.Run(bin, nil, "version", "next")
			require.Equal(t, exitOK, next.ExitCode, "stdout:\n%s\nstderr:\n%s", next.Stdout, next.Stderr)
			assert.Equal(t, "v1.0.1", strings.TrimSpace(next.Stdout))

			res := r.Run(bin, nil, "changelog", "--offline", "--set-version", "1.0.1")
			require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
			log := r.ReadFile("CHANGELOG.md")
			assert.Contains(t, log, "- [**reverted**] Add flowers - "+short(feat)+" (reverted in "+short(rev)+")")
			assert.Contains(t, log, "Water")
			assert.NotContains(t, log, "Revert")
		})
	}
}

func TestRevertPairs_OnlyAPair(t *testing.T) {
	bin := harness.Binary(t)
	r := harness.NewRepo(t)
	r.WriteConfig(revertPairsCfg)
	r.Commit("feat: first")
	r.Tag("v1.0.0")
	feat := changeFile(r, "flowers.txt", "feat: add flowers")
	rev := gitRevert(r)

	res := r.Run(bin, nil, "version", "next")

	require.Equal(t, exitNothingToRelease, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	out := normalize(res.Stdout + " " + res.Stderr) // the error panel re-cases and wraps
	assert.Contains(t, out, "no releasable commits since v1.0.0: every commit since then is reverted in the same release")
	assert.Contains(t, out, "- feat: add flowers ("+short(feat)+"), reverted by "+short(rev))
}

func TestRevertPairs_RevertOfAnEarlierRelease(t *testing.T) {
	bin := harness.Binary(t)
	r := harness.NewRepo(t)
	r.WriteConfig(revertPairsCfg)
	r.Commit("feat: first")
	changeFile(r, "flowers.txt", "feat: add flowers")
	r.Tag("v1.0.0")
	gitRevert(r)

	next := r.Run(bin, nil, "version", "next")
	require.Equal(t, exitOK, next.ExitCode, "stdout:\n%s\nstderr:\n%s", next.Stdout, next.Stderr)
	assert.Equal(t, "v1.0.1", strings.TrimSpace(next.Stdout))

	res := r.Run(bin, nil, "changelog", "--offline", "--set-version", "1.0.1")
	require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	log := r.ReadFile("CHANGELOG.md")
	assert.Contains(t, log, "Revert")
	assert.NotContains(t, log, "[**reverted**]")
}

func TestRevertPairs_CalVerOnlyAPair(t *testing.T) {
	bin := harness.Binary(t, "heraut_testclock")
	r := harness.NewRepo(t)
	r.WriteConfig(calverCfg)
	r.Commit("feat: first")
	r.Tag("2026.10.0")
	feat := changeFile(r, "flowers.txt", "feat: add flowers")
	rev := gitRevert(r)

	res := r.Run(bin, []string{"HERAUT_TEST_NOW=2026-10-20T12:00:00Z"}, "version", "next")

	require.Equal(t, exitNothingToRelease, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	out := normalize(res.Stdout + " " + res.Stderr) // the error panel re-cases and wraps
	assert.Contains(t, out, "no releasable commits since 2026.10.0: every commit since then is reverted in the same release")
	assert.Contains(t, out, "- feat: add flowers ("+short(feat)+"), reverted by "+short(rev))
}

func TestRevertPairs_OnlyAPairBehindMergeCommits(t *testing.T) {
	bin := harness.Binary(t)
	r := harness.NewRepo(t)
	r.WriteConfig(revertPairsCfg)
	r.Commit("feat: first")
	r.Tag("v1.0.0")
	r.Checkout("add-flowers")
	feat := changeFile(r, "flowers.txt", "feat: add flowers")
	r.Switch("main")
	r.Git("merge", "-q", "--no-ff", "-m", "Merge pull request #12 from acme/add-flowers", "add-flowers")
	r.Checkout("revert-flowers")
	r.Git("revert", "--no-edit", feat)
	rev := r.Git("rev-parse", "HEAD")
	r.Switch("main")
	r.Git("merge", "-q", "--no-ff", "-m", "Merge pull request #13 from acme/revert-flowers", "revert-flowers")

	res := r.Run(bin, nil, "version", "next")

	require.Equal(t, exitNothingToRelease, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	out := normalize(res.Stdout + " " + res.Stderr)
	assert.Contains(t, out, "no releasable commits since v1.0.0: every commit since then is reverted in the same release")
	assert.Contains(t, out, "- feat: add flowers ("+short(feat)+"), reverted by "+short(rev))
}
