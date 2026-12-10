package e2e_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/adaouat/heraut/e2e/harness"
)

// The release commit and its tag reach the remote in one push.
func TestAtomicPush_ReleaseSendsTheCommitAndTheTagInOnePush(t *testing.T) {
	bin := harness.Binary(t)
	repo := releaseRepo(t, releaseCfg("    - forge: github\n", ""))
	repo.RecordPushOptions()

	res := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	assert.Equal(t, [][]string{{}}, repo.PushOptions(), "one push")
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "main"))
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
	assert.Contains(t, res.Stdout, "Push commit and tag")
}

// A refused tag leaves the remote as it was, and the same command run again releases.
func TestAtomicPush_ARefusedTagLeavesTheRemoteUntouched(t *testing.T) {
	bin := harness.Binary(t)
	repo := releaseRepo(t, releaseCfg("    - forge: github\n", ""))
	remoteMain := repo.GitRemote("rev-parse", "main")
	repo.RefuseTagPushes()

	failed := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitRuntime, failed.ExitCode, "stdout:\n%s\nstderr:\n%s", failed.Stdout, failed.Stderr)
	assert.Equal(t, remoteMain, repo.GitRemote("rev-parse", "main"), "the remote branch did not move")
	assert.Empty(t, repo.GitRemote("tag", "-l"), "no tag on the remote")
	assert.Empty(t, repo.Git("tag", "-l"), "heraut deleted its local tag")
	out := normalize(failed.Stdout + " " + failed.Stderr)
	commit := repo.Git("rev-parse", "--short", "HEAD")
	assert.Contains(t, out, "nothing was pushed: the release commit "+commit+" is only on your local main")
	assert.Contains(t, out, "run the same heraut command again")
	assert.Nil(t, repo.FakeGitHub().Release(), "nothing published")

	repo.AllowTagPushes()
	retry := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitOK, retry.ExitCode, "stdout:\n%s\nstderr:\n%s", retry.Stdout, retry.Stderr)
	assert.Equal(t, "feat: one", repo.Git("log", "-1", "--format=%s", "HEAD~1"), "one release commit, not two")
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "main"))
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
	assert.Equal(t, "v0.1.0", repo.FakeGitHub().Release()["tag_name"])
}

func TestAtomicPush_ChangelogTagRefusedLeavesTheRemoteUntouched(t *testing.T) {
	bin := harness.Binary(t)
	repo := flowRepo(t, flowCfg)
	repo.Commit("feat: one")
	remoteMain := repo.GitRemote("rev-parse", "main")
	repo.RefuseTagPushes()

	res := repo.Run(bin, nil, "changelog", "--commit", "--tag", "--offline")

	require.Equal(t, exitRuntime, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	assert.Equal(t, remoteMain, repo.GitRemote("rev-parse", "main"))
	assert.Empty(t, repo.GitRemote("tag", "-l"))
	assert.Contains(t, normalize(res.Stdout+" "+res.Stderr), "nothing was pushed")
}

// Different push options for the commit and the tag need two pushes. A refused tag then leaves the
// commit on the remote branch; the message says so, and running again pushes the tag.
func TestAtomicPush_DifferentPushOptionsPushTwiceAndARetryFinishes(t *testing.T) {
	bin := harness.Binary(t)
	repo := releaseRepo(t, releaseCfg("    - forge: github\n", pushOptionsGit))
	repo.RecordPushOptions()
	repo.RefuseTagPushes()

	failed := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitRuntime, failed.ExitCode, "stdout:\n%s\nstderr:\n%s", failed.Stdout, failed.Stderr)
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "main"), "the branch push went through")
	assert.Empty(t, repo.Git("tag", "-l"), "heraut deleted its local tag")
	commit := repo.Git("rev-parse", "--short", "HEAD")
	assert.Contains(t, normalize(failed.Stdout+" "+failed.Stderr),
		"main on origin has the release commit "+commit+", but the tag v0.1.0 was not pushed")

	repo.AllowTagPushes()
	retry := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitOK, retry.ExitCode, "stdout:\n%s\nstderr:\n%s", retry.Stdout, retry.Stderr)
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
	assert.Equal(t, "v0.1.0", repo.FakeGitHub().Release()["tag_name"])
}

// Equal lists go in the one atomic push.
func TestAtomicPush_EqualPushOptionsGoInTheOnePush(t *testing.T) {
	bin := harness.Binary(t)
	repo := flowRepo(t, flowCfg+`git:
  push_options:
    commit: ["ci.variable=DEPLOY=true"]
    tag: ["ci.variable=DEPLOY=true"]
`)
	repo.RecordPushOptions()
	repo.Commit("feat: one")

	runOK(t, repo, bin, "changelog", "--commit", "--tag", "--offline")

	assert.Equal(t, [][]string{{"ci.variable=DEPLOY=true"}}, repo.PushOptions())
	assert.Equal(t, "v0.1.0", repo.GitRemote("tag", "-l"))
}

// A server that does not advertise atomic pushes still gets the release, in two pushes.
func TestAtomicPush_AServerWithoutAtomicGetsTwoPushes(t *testing.T) {
	bin := harness.Binary(t)
	repo := releaseRepo(t, releaseCfg("    - forge: github\n", ""))
	repo.RecordPushOptions()
	repo.DisableAtomicPush()

	res := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	assert.Equal(t, [][]string{{}, {}}, repo.PushOptions(), "the branch, then the tag")
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
	assert.Contains(t, normalize(res.Stdout), "does not support atomic pushes")
}

// Nothing to commit and nothing ahead of the remote: only the tag is pushed.
func TestAtomicPush_NothingToCommitPushesTheTagOnly(t *testing.T) {
	bin := harness.Binary(t, "heraut_testclock")
	repo := flowRepo(t, flowCfg)
	repo.Commit("feat: one")
	now := []string{"HERAUT_TEST_NOW=2026-12-10T10:00:00Z"}
	written := repo.Run(bin, now, "changelog", "--offline")
	require.Equal(t, exitOK, written.ExitCode, "stdout:\n%s\nstderr:\n%s", written.Stdout, written.Stderr)
	repo.Git("add", "CHANGELOG.md")
	repo.Commit("chore(release): 0.1.0") // a release commit is left out of the changelog
	repo.Git("push", "-q", "origin", "main")
	repo.RecordPushOptions()

	res := repo.Run(bin, now, "changelog", "--tag", "--offline")

	require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	assert.Contains(t, normalize(res.Stdout+" "+res.Stderr), "nothing to commit")
	assert.Equal(t, [][]string{{}}, repo.PushOptions(), "one push, the tag")
	assert.Equal(t, repo.Git("rev-parse", "HEAD"), repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
}

// Without a changelog commit (here no changelog block) the tag goes alone, as before.
func TestAtomicPush_NoChangelogPushesTheTagOnly(t *testing.T) {
	bin := harness.Binary(t)
	repo := releaseRepo(t, `version: "1"
versioning:
  strategy: semver
forges:
  - name: github
    platform: github
    repository: acme/widget
    base_url: __GITHUB_URL__
    token_env: GH_TOKEN
release:
  targets:
    - forge: github
`)
	repo.RecordPushOptions()
	head := repo.Git("rev-parse", "HEAD")

	res := repo.Run(bin, tokens, "release", "--offline")

	require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	assert.Equal(t, [][]string{{}}, repo.PushOptions())
	assert.Equal(t, head, repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
	assert.NotEqual(t, head, repo.GitRemote("rev-parse", "main"), "the branch was not pushed")
	assert.Contains(t, res.Stdout, "Push tag")
}

// From a detached CI checkout the commit goes to the CI branch, in the same push as the tag.
func TestAtomicPush_DetachedHEADPushesToTheCIBranchInOnePush(t *testing.T) {
	bin := harness.Binary(t)
	repo := flowRepo(t, flowCfg)
	repo.Commit("feat: one")
	repo.Detach()
	repo.RecordPushOptions()

	res := repo.Run(bin, []string{"CI_COMMIT_BRANCH=main"}, "changelog", "--commit", "--tag", "--offline")

	require.Equal(t, exitOK, res.ExitCode, "stdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	assert.Equal(t, [][]string{{}}, repo.PushOptions())
	assert.Equal(t, repo.GitRemote("rev-parse", "main"), repo.GitRemote("rev-parse", "v0.1.0^{commit}"))
}

func TestAtomicPush_DryRunNamesBothRefs(t *testing.T) {
	bin := harness.Binary(t)
	repo := flowRepo(t, flowCfg)
	repo.Commit("feat: one")

	res := runOK(t, repo, bin, "changelog", "--commit", "--tag", "--dry-run", "--offline")

	assert.Contains(t, res.Stdout, "[dry-run] would push HEAD and refs/tags/v0.1.0 atomically")
}
