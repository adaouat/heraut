package native

import (
	"testing"
	"time"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pc(hash, name, email string) parsedCommit {
	return parsedCommit{raw: rawCommit{Hash: hash, Author: name, Email: email, Date: time.Unix(0, 0)}}
}

func TestAuthorsBefore_FirstRelease_Empty(t *testing.T) {
	mr := exectest.NewMockRunner()
	got, err := authorsBefore(mr, "")
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, mr.Calls, "no prev tag → no git call")
}

func TestAuthorsBefore_Set(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("bob@x\nalice@x\nbob@x\n", "", nil)

	got, err := authorsBefore(mr, "v1.0.0")
	require.NoError(t, err)
	assert.True(t, got["bob@x"])
	assert.True(t, got["alice@x"])
	assert.False(t, got["carol@x"])

	require.Len(t, mr.Calls, 1)
	assert.Equal(t, []string{"log", "v1.0.0", "--format=%aE"}, mr.Calls[0].Args)
}

func TestCollectContributors_FirstTimerFromGit(t *testing.T) {
	commits := []parsedCommit{pc("aaa", "Alice", "alice@x"), pc("bbb", "Bob", "bob@x")}
	before := map[string]bool{"bob@x": true} // bob contributed before; alice is new
	prs := map[string]PullRequest{
		"aaa": {Number: 7, URL: "u7", AuthorLogin: "alice-gh", RefPrefix: "#"},
	}

	got := collectContributors(commits, before, prs)

	require.Len(t, got, 1, "only first-timers are returned")
	c := got[0]
	assert.Equal(t, "alice@x", c.Author.Email)
	assert.Equal(t, "alice-gh", c.Author.Username, "username overlaid from the PR")
	assert.True(t, c.IsFirstTime)
	require.Len(t, c.PRs, 1)
	assert.Equal(t, 7, c.PRs[0].Number)
}

func TestCollectContributors_DedupByEmail_OfflineNoPR(t *testing.T) {
	commits := []parsedCommit{pc("aaa", "Alice", "alice@x"), pc("bbb", "Alice", "alice@x")}
	got := collectContributors(commits, map[string]bool{}, nil)

	require.Len(t, got, 1, "same email deduped to one contributor")
	assert.Equal(t, "Alice", got[0].Author.Name)
	assert.Empty(t, got[0].Author.Username, "no PR → no handle offline")
	assert.Empty(t, got[0].PRs)
	assert.True(t, got[0].IsFirstTime)
}

// TestCollectContributors_OverlaysFirstPRBearingCommit: a first-timer whose earliest commit is
// not PR-linked but a later commit is should still render, using the later commit's PR (T149).
func TestCollectContributors_OverlaysFirstPRBearingCommit(t *testing.T) {
	commits := []parsedCommit{
		pc("aaa", "Alice", "alice@x"), // no PR
		pc("bbb", "Alice", "alice@x"), // has the PR
	}
	prs := map[string]PullRequest{
		"bbb": {Number: 9, URL: "u9", AuthorLogin: "alice-gh", RefPrefix: "#"},
	}

	got := collectContributors(commits, map[string]bool{}, prs)

	require.Len(t, got, 1)
	assert.Equal(t, "alice-gh", got[0].Author.Username, "PR overlaid from the first PR-bearing commit")
	require.Len(t, got[0].PRs, 1)
	assert.Equal(t, 9, got[0].PRs[0].Number)
}

// TestCollectContributors_CollectsEveryDistinctPR: a first-timer who opened more than one PR in
// their first release is credited for all of them, not just the first PR-bearing commit (T262).
func TestCollectContributors_CollectsEveryDistinctPR(t *testing.T) {
	commits := []parsedCommit{
		pc("aaa", "Alice", "alice@x"),
		pc("bbb", "Alice", "alice@x"), // no PR — must not break the scan
		pc("ccc", "Alice", "alice@x"),
	}
	prs := map[string]PullRequest{
		"aaa": {Number: 7, URL: "u7", AuthorLogin: "alice-gh", RefPrefix: "#"},
		"ccc": {Number: 9, URL: "u9", AuthorLogin: "alice-gh", RefPrefix: "#"},
	}

	got := collectContributors(commits, map[string]bool{}, prs)

	require.Len(t, got, 1)
	require.Len(t, got[0].PRs, 2, "both distinct PRs credited")
	assert.Equal(t, 7, got[0].PRs[0].Number, "first-seen order")
	assert.Equal(t, 9, got[0].PRs[1].Number)
}

// TestCollectContributors_DedupsSamePRAcrossCommits: a rebase-merged PR can attach the same PR
// number to multiple commits — it must appear once in PRs, not once per commit.
func TestCollectContributors_DedupsSamePRAcrossCommits(t *testing.T) {
	commits := []parsedCommit{
		pc("aaa", "Alice", "alice@x"),
		pc("bbb", "Alice", "alice@x"),
	}
	prs := map[string]PullRequest{
		"aaa": {Number: 7, URL: "u7", AuthorLogin: "alice-gh", RefPrefix: "#"},
		"bbb": {Number: 7, URL: "u7", AuthorLogin: "alice-gh", RefPrefix: "#"},
	}

	got := collectContributors(commits, map[string]bool{}, prs)

	require.Len(t, got, 1)
	require.Len(t, got[0].PRs, 1, "same PR number deduped across commits")
	assert.Equal(t, 7, got[0].PRs[0].Number)
}

// TestCollectContributors_EmptyEmailSkipped: a commit with no author email is skipped, not
// collapsed into a single empty-email contributor.
func TestCollectContributors_EmptyEmailSkipped(t *testing.T) {
	commits := []parsedCommit{pc("aaa", "Nameless", ""), pc("bbb", "Bob", "bob@x")}
	got := collectContributors(commits, map[string]bool{}, nil)

	require.Len(t, got, 1)
	assert.Equal(t, "bob@x", got[0].Author.Email)
}

// TestRenderedCommits_FiltersToGroups: only commits that survive classification (present in the
// rendered groups) feed contributor computation, so excluded-type authors (e.g. a bot's
// chore(deps)) are not celebrated (T149). Original order is preserved.
func TestRenderedCommits_FiltersToGroups(t *testing.T) {
	all := []rawCommit{{Hash: "aaa"}, {Hash: "bbb"}, {Hash: "ccc"}}
	groups := []group{{commits: []parsedCommit{{raw: rawCommit{Hash: "aaa"}}, {raw: rawCommit{Hash: "ccc"}}}}}

	got := renderedCommits(all, groups)

	require.Len(t, got, 2, "bbb (not in any group → excluded) is dropped")
	assert.Equal(t, "aaa", got[0].Hash)
	assert.Equal(t, "ccc", got[1].Hash, "order preserved")
}

// Two emails new in the same release that resolve to the same forge handle are one person: one
// entry, credited with the PRs of both, under the first email seen.
func TestCollectContributors_OneEntryPerHandle(t *testing.T) {
	tests := []struct {
		name    string
		prs     map[string]PullRequest
		before  map[string]bool
		want    []string // the email of each entry, in order
		wantPRs [][]int
	}{
		{
			name: "same handle: one entry, both PRs",
			prs: map[string]PullRequest{
				"aaa": {Number: 1, AuthorLogin: "ada"},
				"bbb": {Number: 2, AuthorLogin: "ada"},
			},
			want:    []string{"ada@work.example.com"},
			wantPRs: [][]int{{1, 2}},
		},
		{
			name: "same handle, one PR across both emails: credited once",
			prs: map[string]PullRequest{
				"aaa": {Number: 1, AuthorLogin: "ada"},
				"bbb": {Number: 1, AuthorLogin: "ada"},
			},
			want:    []string{"ada@work.example.com"},
			wantPRs: [][]int{{1}},
		},
		{
			name: "different handles: two entries",
			prs: map[string]PullRequest{
				"aaa": {Number: 1, AuthorLogin: "ada"},
				"bbb": {Number: 2, AuthorLogin: "grace"},
			},
			want:    []string{"ada@work.example.com", "ada@home.example.com"},
			wantPRs: [][]int{{1}, {2}},
		},
		{
			name:    "no handle (offline): entries stay per email",
			want:    []string{"ada@work.example.com", "ada@home.example.com"},
			wantPRs: [][]int{nil, nil},
		},
		{
			name: "a new email whose handle a returning author in the release has: not new",
			prs: map[string]PullRequest{
				"aaa": {Number: 1, AuthorLogin: "ada"},
				"bbb": {Number: 2, AuthorLogin: "ada"},
			},
			before: map[string]bool{"ada@work.example.com": true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			commits := []parsedCommit{pc("aaa", "Ada", "ada@work.example.com"), pc("bbb", "Ada", "ada@home.example.com")}
			before := tc.before
			if before == nil {
				before = map[string]bool{}
			}

			got := collectContributors(commits, before, tc.prs)

			require.Len(t, got, len(tc.want))
			for i, c := range got {
				assert.Equal(t, tc.want[i], c.Author.Email)
				var numbers []int
				for _, pr := range c.PRs {
					numbers = append(numbers, pr.Number)
				}
				assert.Equal(t, tc.wantPRs[i], numbers)
			}
		})
	}
}

// A revert folded into its reverted commit's line is shown, so its author counts.
func TestRenderedCommits_IncludesRevert(t *testing.T) {
	all := []rawCommit{{Hash: "aaa"}, {Hash: "bbb"}, {Hash: "ccc"}}
	groups := []group{{commits: []parsedCommit{{raw: rawCommit{Hash: "aaa"}, revertedBy: &rawCommit{Hash: "bbb"}}}}}

	got := renderedCommits(all, groups)

	require.Len(t, got, 2)
	assert.Equal(t, "aaa", got[0].Hash)
	assert.Equal(t, "bbb", got[1].Hash)
}
