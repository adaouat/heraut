package pipeline

import (
	"errors"
	"testing"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCommitChangelog_StagedCommits verifies the normal path: add stages the file, the staged-check
// sees a change, and commit runs. The push is pushRelease's (ADR-0083). Reports committed=true.
func TestCommitChangelog_StagedCommits(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)               // git add
	mr.QueueResponse("CHANGELOG.md\n", "", nil) // git diff --cached --name-only (staged)
	mr.QueueResponse("", "", nil)               // git commit

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", true)
	require.NoError(t, err)
	assert.True(t, committed)
	assert.True(t, g.branchPending)

	require.Len(t, mr.Calls, 3)
	assert.Equal(t, []string{"add", "CHANGELOG.md"}, mr.Calls[0].Args)
	assert.Equal(t, []string{"diff", "--cached", "--name-only"}, mr.Calls[1].Args)
	assert.Equal(t, "commit", mr.Calls[2].Args[0])
}

// TestCommitChangelog_StagesMultipleFiles verifies that every path in files is staged with a
// single `git add` call — not one call per file — when a hook (post_bump/pre_changelog,
// ADR-0061) declares additional stage patterns alongside the changelog.
func TestCommitChangelog_StagesMultipleFiles(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)                              // git add
	mr.QueueResponse("CHANGELOG.md\ncomposer.json\n", "", nil) // git diff --cached --name-only (staged)
	mr.QueueResponse("", "", nil)                              // git commit

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md", "composer.json"}, "chore(release): 1.2.3", true)
	require.NoError(t, err)
	assert.True(t, committed)

	require.Len(t, mr.Calls, 3)
	assert.Equal(t, []string{"add", "CHANGELOG.md", "composer.json"}, mr.Calls[0].Args)
}

// TestCommitChangelog_ChangelogUnchangedButStagedFileChanged_StillCommits proves the
// staged-check looks at the whole index, not just the changelog: when only a hook-declared
// stage file actually changed, hasStagedChanges still reports true and the commit proceeds.
func TestCommitChangelog_ChangelogUnchangedButStagedFileChanged_StillCommits(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)                // git add
	mr.QueueResponse("composer.json\n", "", nil) // git diff --cached --name-only (only composer.json staged)
	mr.QueueResponse("", "", nil)                // git commit

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md", "composer.json"}, "chore(release): 1.2.3", true)
	require.NoError(t, err)
	assert.True(t, committed)

	require.Len(t, mr.Calls, 3)
	assert.Equal(t, []string{"add", "CHANGELOG.md", "composer.json"}, mr.Calls[0].Args)
}

// TestCommitChangelog_ZeroMatchStagePattern_PropagatesGitAddError proves a stage pattern
// matching nothing on disk is a plain `git add` failure — git's own pathspec matching handles
// this, so commitChangelog adds no detection of its own (ADR-0061 Design §4).
func TestCommitChangelog_ZeroMatchStagePattern_PropagatesGitAddError(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", errors.New("fatal: pathspec 'nonexistent.txt' did not match any files"))

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md", "nonexistent.txt"}, "chore(release): 1.2.3", true)
	require.Error(t, err)
	assert.False(t, committed)
	assert.Contains(t, err.Error(), "git add")
	assert.Contains(t, err.Error(), "pathspec")

	require.Len(t, mr.Calls, 1)
	assert.Equal(t, []string{"add", "CHANGELOG.md", "nonexistent.txt"}, mr.Calls[0].Args)
}

// TestCommitChangelog_NothingStagedSkips verifies that when `git add` stages nothing
// (the changelog is byte-identical to the last commit) and no push is requested, commit and
// push are skipped and committed=false is reported without error.
func TestCommitChangelog_NothingStagedSkips(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git add
	mr.QueueResponse("", "", nil) // git diff --cached --name-only (empty: nothing staged)

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", false)
	require.NoError(t, err)
	assert.False(t, committed)

	require.Len(t, mr.Calls, 2)
	assert.Equal(t, []string{"add", "CHANGELOG.md"}, mr.Calls[0].Args)
	assert.Equal(t, []string{"diff", "--cached", "--name-only"}, mr.Calls[1].Args)
}

// TestCommitChangelog_NothingStagedStillHasACommitToPush covers T360: a retry after a failed push
// finds the changelog already committed locally, so nothing is staged, but the release commit is
// still ahead of its upstream — the branch must be pushed anyway.
func TestCommitChangelog_NothingStagedStillHasACommitToPush(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)    // git add
	mr.QueueResponse("", "", nil)    // git diff --cached --name-only (empty: nothing staged)
	mr.QueueResponse("1\n", "", nil) // git rev-list --count @{u}..HEAD

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", true)
	require.NoError(t, err)
	assert.False(t, committed)
	assert.True(t, g.branchPending)

	require.Len(t, mr.Calls, 3)
	assert.Equal(t, []string{"rev-list", "--count", "@{u}..HEAD"}, mr.Calls[2].Args)
}

// TestCommitChangelog_NothingStagedNothingToPush keeps the pre-T360 behaviour where there is
// nothing to deliver or no way to tell: HEAD already on its upstream, a detached HEAD (the norm in
// CI checkouts) or a branch without an upstream make `git push origin HEAD` pointless or failing.
func TestCommitChangelog_NothingStagedNothingToPush(t *testing.T) {
	tests := []struct {
		name string
		out  string
		err  error
	}{
		{"HEAD is already on its upstream", "0\n", nil},
		{"detached HEAD or no upstream", "", errors.New("fatal: no upstream configured")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("", "", nil)        // git add
			mr.QueueResponse("", "", nil)        // git diff --cached (nothing staged)
			mr.QueueResponse(tc.out, "", tc.err) // git rev-list --count @{u}..HEAD

			g := gitHelper{runner: mr}
			committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", true)
			require.NoError(t, err)
			assert.False(t, committed)
			assert.False(t, g.branchPending, "nothing for the branch")
			require.Len(t, mr.Calls, 3)
		})
	}
}

// TestPushRelease_RetryPushError propagates a failed push on the T360 retry path: the branch alone,
// no tag (heraut changelog --commit).
func TestPushRelease_RetryPushError(t *testing.T) {
	mr := exectest.NewMockRunner()
	unreachable := errors.New("remote unreachable")
	mr.QueueResponse("", "", unreachable) // git push fails
	mr.QueueResponse("abc1234\n", "", nil)
	mr.QueueResponse("main\n", "", nil)

	g := gitHelper{runner: mr, branchPending: true}
	_, err := g.pushRelease("", nil, nil)
	require.ErrorIs(t, err, unreachable)
	assert.Contains(t, err.Error(), "git push")
	assert.False(t, g.pushed)
}

// TestCommitChangelog_DiffError propagates a genuine `git diff --cached` failure
// rather than misreading it as "nothing staged".
func TestCommitChangelog_DiffError(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)                                 // git add
	mr.QueueResponse("", "", errors.New("fatal: not a git repo")) // git diff fails

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", true)
	require.Error(t, err)
	assert.False(t, committed)
	assert.Contains(t, err.Error(), "git diff --cached")

	require.Len(t, mr.Calls, 2)
}

// TestCommitChangelog_UsesInteractiveRunnerForCommit covers T260 (forge v0.19.0's CmdRunner.
// Interactive mode): `git commit` is the one call that can trigger a GPG pinentry prompt, so it
// must run through the interactive runner (stdin/stdout/stderr connected directly to the
// terminal) when one is configured — every other call (add, diff --cached) keeps using the
// regular, captured-output runner, since Interactive mode returns empty stdout/stderr and those
// calls depend on what they capture.
func TestCommitChangelog_UsesInteractiveRunnerForCommit(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)               // git add
	mr.QueueResponse("CHANGELOG.md\n", "", nil) // git diff --cached --name-only (staged)

	interactive := exectest.NewMockRunner()
	interactive.QueueResponse("", "", nil) // git commit

	g := gitHelper{runner: mr, interactiveRunner: interactive}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", true)
	require.NoError(t, err)
	assert.True(t, committed)

	require.Len(t, mr.Calls, 2, "add/diff go through the regular runner")
	assert.Equal(t, []string{"add", "CHANGELOG.md"}, mr.Calls[0].Args)
	assert.Equal(t, []string{"diff", "--cached", "--name-only"}, mr.Calls[1].Args)
	require.Len(t, interactive.Calls, 1, "commit goes through the interactive runner")
	assert.Equal(t, "commit", interactive.Calls[0].Args[0])
}

// TestCommitChangelog_NoInteractiveRunnerFallsBackToRegular verifies that when no interactive
// runner is configured (the zero value — every existing gitHelper{runner: mr} test construction),
// the commit call falls back to the regular runner exactly as it always has. This is what keeps
// every pre-existing test in this file passing unchanged.
func TestCommitChangelog_NoInteractiveRunnerFallsBackToRegular(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)               // git add
	mr.QueueResponse("CHANGELOG.md\n", "", nil) // git diff --cached --name-only (staged)
	mr.QueueResponse("", "", nil)               // git commit

	g := gitHelper{runner: mr}
	committed, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", true)
	require.NoError(t, err)
	assert.True(t, committed)
	require.Len(t, mr.Calls, 3)
}

// TestTag_Signed_UsesInteractiveRunner covers T260: `git tag -s` also invokes GPG, so it needs the
// same interactive-runner treatment as commit.
func TestTag_Signed_UsesInteractiveRunner(t *testing.T) {
	mr := exectest.NewMockRunner()
	interactive := exectest.NewMockRunner()
	interactive.QueueResponse("", "", nil) // git tag -s

	g := gitHelper{runner: mr, interactiveRunner: interactive}
	err := g.tag("v1.2.3", "chore(release): 1.2.3", true, true)
	require.NoError(t, err)

	assert.Empty(t, mr.Calls, "a signed tag never touches the regular runner")
	require.Len(t, interactive.Calls, 1)
	assert.Equal(t, []string{"tag", "-s", "v1.2.3", "-m", "chore(release): 1.2.3"}, interactive.Calls[0].Args)
}

// TestTag_Unsigned_UsesRegularRunner verifies an unsigned (annotated) tag — no GPG involved —
// keeps using the regular runner even when an interactive one is configured.
func TestTag_Unsigned_UsesRegularRunner(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)
	interactive := exectest.NewMockRunner()

	g := gitHelper{runner: mr, interactiveRunner: interactive}
	err := g.tag("v1.2.3", "chore(release): 1.2.3", true, false)
	require.NoError(t, err)

	require.Len(t, mr.Calls, 1)
	assert.Equal(t, []string{"tag", "-a", "v1.2.3", "-m", "chore(release): 1.2.3"}, mr.Calls[0].Args)
	assert.Empty(t, interactive.Calls)
}

func TestPushRelease_PushOptions(t *testing.T) {
	tests := []struct {
		name string
		opts []string
		want []string
	}{
		{"none", nil, []string{"push", "origin", "HEAD"}},
		{"empty list", []string{}, []string{"push", "origin", "HEAD"}},
		{"one", []string{"ci.skip"}, []string{"push", "--push-option=ci.skip", "origin", "HEAD"}},
		{
			"several, in order",
			[]string{"ci.skip", "ci.variable=DEPLOY=true"},
			[]string{"push", "--push-option=ci.skip", "--push-option=ci.variable=DEPLOY=true", "origin", "HEAD"},
		},
		{"a value starting with a dash stays one argument", []string{"-f"}, []string{"push", "--push-option=-f", "origin", "HEAD"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("", "", nil) // git push

			g := gitHelper{runner: mr, branchPending: true}
			_, err := g.pushRelease("", tc.opts, nil)
			require.NoError(t, err)

			require.Len(t, mr.Calls, 1)
			assert.Equal(t, tc.want, mr.Calls[0].Args)
		})
	}
}

func TestPushRelease_PushOptionsWithoutPush(t *testing.T) {
	mr := exectest.NewMockRunner()

	g := gitHelper{runner: mr}
	_, err := g.pushRelease("", []string{"ci.skip"}, nil)
	require.NoError(t, err)
	assert.Empty(t, mr.Calls, "nothing to push, so the options go nowhere")
}

func TestPushRelease_TagPushOptions(t *testing.T) {
	tests := []struct {
		name string
		opts []string
		want []string
	}{
		{"none", nil, []string{"push", "origin", "refs/tags/v1.2.3"}},
		{"one", []string{"ci.variable=DEPLOY=true"}, []string{"push", "--push-option=ci.variable=DEPLOY=true", "origin", "refs/tags/v1.2.3"}},
		{"several, in order", []string{"a", "b"}, []string{"push", "--push-option=a", "--push-option=b", "origin", "refs/tags/v1.2.3"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("", "", nil)

			g := gitHelper{runner: mr}
			_, err := g.pushRelease("v1.2.3", nil, tc.opts)
			require.NoError(t, err)

			require.Len(t, mr.Calls, 1)
			assert.Equal(t, tc.want, mr.Calls[0].Args)
		})
	}
}

func TestPushRelease_PushOptionsRefusedIsWrapped(t *testing.T) {
	mr := exectest.NewMockRunner()
	refused := errors.New("fatal: the receiving end does not support push options")
	mr.QueueResponse("", "", refused)
	mr.QueueResponse("", "", nil) // git tag -d

	g := gitHelper{runner: mr}
	_, err := g.pushRelease("v1.2.3", nil, []string{"ci.skip"})
	require.ErrorIs(t, err, refused)
	assert.Contains(t, err.Error(), "git push")
	assert.Contains(t, err.Error(), "the tag v1.2.3 was not pushed")
}
