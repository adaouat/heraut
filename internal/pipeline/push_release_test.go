package pipeline

import (
	"errors"
	"testing"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errRejected = errors.New("git: exit status 1: ! [remote rejected] v1.2.3 -> v1.2.3 (failed)")

func pushCalls(mr *exectest.MockRunner) [][]string {
	calls := make([][]string, len(mr.Calls))
	for i, c := range mr.Calls {
		calls[i] = c.Args
	}
	return calls
}

func TestPushRelease_Refs(t *testing.T) {
	tests := []struct {
		name          string
		branchPending bool
		pushBranch    string
		tag           string
		commitOpts    []string
		tagOpts       []string
		want          [][]string
	}{
		{
			name: "commit and tag go in one atomic push", branchPending: true, tag: "v1.2.3",
			want: [][]string{{"push", "--atomic", "origin", "HEAD", "refs/tags/v1.2.3"}},
		},
		{
			name: "equal push options are sent once", branchPending: true, tag: "v1.2.3",
			commitOpts: []string{"ci.skip"}, tagOpts: []string{"ci.skip"},
			want: [][]string{{"push", "--atomic", "--push-option=ci.skip", "origin", "HEAD", "refs/tags/v1.2.3"}},
		},
		{
			name: "a detached HEAD names the CI branch", branchPending: true, pushBranch: "main", tag: "v1.2.3",
			want: [][]string{{"push", "--atomic", "origin", "HEAD:refs/heads/main", "refs/tags/v1.2.3"}},
		},
		{
			name: "different push options fall back to two pushes, branch first", branchPending: true, tag: "v1.2.3",
			commitOpts: []string{"ci.skip"}, tagOpts: []string{"ci.variable=DEPLOY=true", "-x"},
			want: [][]string{
				{"push", "--push-option=ci.skip", "origin", "HEAD"},
				{"push", "--push-option=ci.variable=DEPLOY=true", "--push-option=-x", "origin", "refs/tags/v1.2.3"},
			},
		},
		{
			name: "nothing to push on the branch: the tag alone, not atomic", tag: "v1.2.3",
			commitOpts: []string{"ci.skip"}, tagOpts: []string{"t"},
			want: [][]string{{"push", "--push-option=t", "origin", "refs/tags/v1.2.3"}},
		},
		{
			name: "no tag: the branch alone", branchPending: true, commitOpts: []string{"ci.skip"},
			want: [][]string{{"push", "--push-option=ci.skip", "origin", "HEAD"}},
		},
		{name: "nothing at all", want: [][]string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			for range tc.want {
				mr.QueueResponse("", "", nil)
			}
			g := gitHelper{runner: mr, branchPending: tc.branchPending, pushBranch: tc.pushBranch}

			subs, err := g.pushRelease(tc.tag, tc.commitOpts, tc.tagOpts)

			require.NoError(t, err)
			assert.Empty(t, subs)
			assert.Equal(t, tc.want, pushCalls(mr))
			assert.Equal(t, tc.branchPending, g.pushed, "pushed records whether the branch reached origin")
		})
	}
}

// A server without the atomic capability makes git refuse before it sends anything; heraut then
// pushes the branch and the tag one after the other, and says so.
func TestPushRelease_AtomicUnsupportedFallsBackToTwoPushes(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "error: the receiving end does not support --atomic push\n", errors.New("git: exit status 1"))
	mr.QueueResponse("", "", nil)
	mr.QueueResponse("", "", nil)
	g := gitHelper{runner: mr, branchPending: true}

	subs, err := g.pushRelease("v1.2.3", nil, nil)

	require.NoError(t, err)
	assert.Equal(t, [][]string{
		{"push", "--atomic", "origin", "HEAD", "refs/tags/v1.2.3"},
		{"push", "origin", "HEAD"},
		{"push", "origin", "refs/tags/v1.2.3"},
	}, pushCalls(mr))
	require.Len(t, subs, 1)
	assert.Contains(t, subs[0], "does not support atomic pushes")
	assert.True(t, g.pushed)
}

func TestPushRelease_FailureSaysWhatIsWhere(t *testing.T) {
	tests := []struct {
		name          string
		branchPending bool
		tag           string
		tagOpts       []string
		queue         func(mr *exectest.MockRunner)
		wantCalls     [][]string
		wantPushed    bool
		want          []string
	}{
		{
			name: "atomic push refused: nothing pushed, the local tag is deleted", branchPending: true, tag: "v1.2.3",
			queue: func(mr *exectest.MockRunner) {
				mr.QueueResponse("", "", errRejected)  // push --atomic
				mr.QueueResponse("", "", nil)          // tag -d
				mr.QueueResponse("abc1234\n", "", nil) // rev-parse --short HEAD
				mr.QueueResponse("main\n", "", nil)    // symbolic-ref --short -q HEAD
			},
			wantCalls: [][]string{
				{"push", "--atomic", "origin", "HEAD", "refs/tags/v1.2.3"},
				{"tag", "-d", "v1.2.3"},
				{"rev-parse", "--short", "HEAD"},
				{"symbolic-ref", "--short", "-q", "HEAD"},
			},
			want: []string{
				"remote rejected",
				"nothing was pushed: the release commit abc1234 is only on your local main",
				"heraut deleted its local tag v1.2.3",
				"run the same heraut command again",
			},
		},
		{
			name: "two pushes, the tag refused: the branch has the commit", branchPending: true, tag: "v1.2.3",
			tagOpts: []string{"t"},
			queue: func(mr *exectest.MockRunner) {
				mr.QueueResponse("", "", nil)          // push branch
				mr.QueueResponse("", "", errRejected)  // push tag
				mr.QueueResponse("", "", nil)          // tag -d
				mr.QueueResponse("abc1234\n", "", nil) // rev-parse --short HEAD
				mr.QueueResponse("main\n", "", nil)    // symbolic-ref --short -q HEAD
			},
			wantCalls: [][]string{
				{"push", "origin", "HEAD"},
				{"push", "--push-option=t", "origin", "refs/tags/v1.2.3"},
				{"tag", "-d", "v1.2.3"},
				{"rev-parse", "--short", "HEAD"},
				{"symbolic-ref", "--short", "-q", "HEAD"},
			},
			wantPushed: true,
			want: []string{
				"main on origin has the release commit abc1234, but the tag v1.2.3 was not pushed",
				"heraut deleted its local tag v1.2.3",
				"from the new tip of main",
			},
		},
		{
			name: "the tag alone refused", tag: "v1.2.3",
			queue: func(mr *exectest.MockRunner) {
				mr.QueueResponse("", "", errRejected) // push tag
				mr.QueueResponse("", "", nil)         // tag -d
			},
			wantCalls: [][]string{
				{"push", "origin", "refs/tags/v1.2.3"},
				{"tag", "-d", "v1.2.3"},
			},
			want: []string{"nothing was pushed: the tag v1.2.3 was not pushed", "heraut deleted its local tag v1.2.3"},
		},
		{
			name: "the local tag cannot be deleted: say how", branchPending: true, tag: "v1.2.3",
			queue: func(mr *exectest.MockRunner) {
				mr.QueueResponse("", "", errRejected)             // push --atomic
				mr.QueueResponse("", "", errors.New("tag -d: x")) // tag -d
				mr.QueueResponse("abc1234\n", "", nil)            // rev-parse --short HEAD
				mr.QueueResponse("main\n", "", nil)               // symbolic-ref --short -q HEAD
			},
			wantCalls: [][]string{
				{"push", "--atomic", "origin", "HEAD", "refs/tags/v1.2.3"},
				{"tag", "-d", "v1.2.3"},
				{"rev-parse", "--short", "HEAD"},
				{"symbolic-ref", "--short", "-q", "HEAD"},
			},
			want: []string{"the local tag v1.2.3 is still there: delete it (git tag -d v1.2.3), then run the same heraut command again"},
		},
		{
			name: "no tag: the branch push refused", branchPending: true,
			queue: func(mr *exectest.MockRunner) {
				mr.QueueResponse("", "", errRejected)  // push branch
				mr.QueueResponse("abc1234\n", "", nil) // rev-parse --short HEAD
				mr.QueueResponse("main\n", "", nil)    // symbolic-ref --short -q HEAD
			},
			wantCalls: [][]string{
				{"push", "origin", "HEAD"},
				{"rev-parse", "--short", "HEAD"},
				{"symbolic-ref", "--short", "-q", "HEAD"},
			},
			want: []string{"nothing was pushed: the release commit abc1234 is only on your local main", "run the same heraut command again"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			tc.queue(mr)
			g := gitHelper{runner: mr, branchPending: tc.branchPending}

			_, err := g.pushRelease(tc.tag, nil, tc.tagOpts)

			require.Error(t, err)
			assert.ErrorIs(t, err, errRejected, "git's own error stays inspectable")
			for _, w := range tc.want {
				assert.Contains(t, err.Error(), w)
			}
			assert.Equal(t, tc.wantCalls, pushCalls(mr))
			assert.Equal(t, tc.wantPushed, g.pushed)
		})
	}
}

// From a detached CI checkout the branch is the one the commit is pushed to: no symbolic-ref call.
func TestPushRelease_FailureFromADetachedHEADNamesTheCIBranch(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", errRejected)  // push --atomic
	mr.QueueResponse("", "", nil)          // tag -d
	mr.QueueResponse("abc1234\n", "", nil) // rev-parse --short HEAD
	g := gitHelper{runner: mr, branchPending: true, pushBranch: "release"}

	_, err := g.pushRelease("v1.2.3", nil, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "the release commit abc1234 is only on your local release")
	assert.Len(t, mr.Calls, 3)
}

// commitChangelog no longer pushes: it records whether the branch has something to push.
func TestCommitChangelog_DoesNotPush(t *testing.T) {
	tests := []struct {
		name        string
		staged      string
		push        bool
		ahead       *string // nil: rev-list is not asked
		wantPending bool
		wantCalls   int
	}{
		{name: "committed, push on", staged: "CHANGELOG.md\n", push: true, wantPending: true, wantCalls: 3},
		{name: "committed, --no-push", staged: "CHANGELOG.md\n", push: false, wantCalls: 3},
		{name: "nothing staged, ahead of upstream", push: true, ahead: new("1\n"), wantPending: true, wantCalls: 3},
		{name: "nothing staged, up to date", push: true, ahead: new("0\n"), wantCalls: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("", "", nil)        // git add
			mr.QueueResponse(tc.staged, "", nil) // git diff --cached
			if tc.staged != "" {
				mr.QueueResponse("", "", nil) // git commit
			}
			if tc.ahead != nil {
				mr.QueueResponse(*tc.ahead, "", nil) // git rev-list --count @{u}..HEAD
			}
			g := gitHelper{runner: mr}

			_, err := g.commitChangelog([]string{"CHANGELOG.md"}, "chore(release): 1.2.3", tc.push)

			require.NoError(t, err)
			assert.Equal(t, tc.wantPending, g.branchPending)
			assert.Len(t, mr.Calls, tc.wantCalls)
			for _, c := range mr.Calls {
				assert.NotEqual(t, "push", c.Args[0], "commitChangelog never pushes")
			}
		})
	}
}
