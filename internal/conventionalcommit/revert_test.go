package conventionalcommit_test

import (
	"strings"
	"testing"

	"github.com/adaouat/heraut/internal/conventionalcommit"
	"github.com/stretchr/testify/assert"
)

func TestPairReverts(t *testing.T) {
	h := func(c byte) string { return strings.Repeat(string(c), 40) }
	h64 := func(c byte) string { return strings.Repeat(string(c), 64) }
	msg := func(hash, text string) conventionalcommit.Message {
		return conventionalcommit.Message{Hash: hash, Text: text}
	}
	pair := func(reverted, revert string, reapply bool) conventionalcommit.Pair {
		return conventionalcommit.Pair{Reverted: reverted, Revert: revert, Reapply: reapply}
	}

	tests := []struct {
		name    string
		commits []conventionalcommit.Message
		want    []conventionalcommit.Pair
	}{
		{
			name: "git revert pairs by body line",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "Revert \"feat: x\"\n\nThis reverts commit "+h('a')+"."),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "skill form pairs by Refs short hash",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "revert: feat: x\n\nRefs: "+h('a')[:7]),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "Refs token is case-insensitive and splits on commas and spaces",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "revert: other\n\nrefs: #12, "+h('a')[:7]),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "hand-written pairs by subject",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "revert: feat: x"),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "subject picks the nearest earlier",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "feat: x"),
				msg(h('c'), "revert: feat: x"),
			},
			want: []conventionalcommit.Pair{pair(h('b'), h('c'), false)},
		},
		{
			name: "word revert alone is not a revert",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: add revert mechanism on project task"),
			},
			want: nil,
		},
		{
			name: "fix with Refs to a commit in range is not a revert",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "fix: y\n\nRefs: "+h('a')),
			},
			want: nil,
		},
		{
			name: "ambiguous Refs prefix ignored",
			commits: []conventionalcommit.Message{
				msg("abc1234"+strings.Repeat("1", 33), "feat: x"),
				msg("abc1234"+strings.Repeat("2", 33), "feat: y"),
				msg(h('c'), "revert: z\n\nRefs: abc1234"),
			},
			want: nil,
		},
		{
			name: "ticket Refs ignored",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "revert: other\n\nRefs: #12"),
			},
			want: nil,
		},
		{
			name: "target outside the range",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "Revert \"feat: y\"\n\nThis reverts commit "+h('f')+"."),
			},
			want: nil,
		},
		{
			name: "reapply cancels the revert, A stays",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "Revert \"feat: x\"\n\nThis reverts commit "+h('a')+"."),
				msg(h('c'), "Reapply \"feat: x\"\n\nThis reverts commit "+h('b')+"."),
			},
			want: []conventionalcommit.Pair{pair(h('b'), h('c'), true)},
		},
		{
			name: "chain ending in a revert",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "Revert \"feat: x\"\n\nThis reverts commit "+h('a')+"."),
				msg(h('c'), "Revert \"Revert \"feat: x\"\"\n\nThis reverts commit "+h('b')+"."),
				msg(h('d'), "Revert \"Revert \"Revert \"feat: x\"\"\"\n\nThis reverts commit "+h('c')+"."),
			},
			want: []conventionalcommit.Pair{pair(h('c'), h('d'), true), pair(h('a'), h('b'), false)},
		},
		{
			name: "second revert of the same commit",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "Revert \"feat: x\"\n\nThis reverts commit "+h('a')+"."),
				msg(h('c'), "Revert \"feat: x\"\n\nThis reverts commit "+h('a')+"."),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('c'), false)},
		},
		{
			name: "merge revert never pairs",
			commits: []conventionalcommit.Message{
				msg(h('a'), "Merge branch 'x'"),
				msg(h('b'), "Revert \"Merge branch 'x'\"\n\nThis reverts commit "+h('a')+", reversing\nchanges made to "+h('9')+"."),
			},
			want: nil,
		},
		{
			name: "reapply of a merge revert pairs",
			commits: []conventionalcommit.Message{
				msg(h('a'), "Merge branch 'x'"),
				msg(h('b'), "Revert \"Merge branch 'x'\"\n\nThis reverts commit "+h('a')+", reversing\nchanges made to "+h('9')+"."),
				msg(h('c'), "Reapply \"Merge branch 'x'\"\n\nThis reverts commit "+h('b')+"."),
			},
			want: []conventionalcommit.Pair{pair(h('b'), h('c'), true)},
		},
		{
			name: "non-conventional reverted commit",
			commits: []conventionalcommit.Message{
				msg(h('a'), "Update readme"),
				msg(h('b'), "Revert \"Update readme\"\n\nThis reverts commit "+h('a')+"."),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "CRLF body",
			commits: []conventionalcommit.Message{
				msg(h('a'), "feat: x"),
				msg(h('b'), "Revert \"feat: x\"\r\n\r\nThis reverts commit "+h('a')+".\r\n"),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "body line pairs a revert listed before its target",
			commits: []conventionalcommit.Message{
				msg(h('b'), "Revert \"feat: x\"\n\nThis reverts commit "+h('a')+"."),
				msg(h('a'), "feat: x"),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "Refs pairs a revert listed before its target",
			commits: []conventionalcommit.Message{
				msg(h('b'), "revert: feat: x\n\nRefs: "+h('a')[:7]),
				msg(h('a'), "feat: x"),
			},
			want: []conventionalcommit.Pair{pair(h('a'), h('b'), false)},
		},
		{
			name: "sha256 hash",
			commits: []conventionalcommit.Message{
				msg(h64('a'), "feat: x"),
				msg(h64('b'), "Revert \"feat: x\"\n\nThis reverts commit "+h64('a')+"."),
			},
			want: []conventionalcommit.Pair{pair(h64('a'), h64('b'), false)},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, conventionalcommit.PairReverts(tc.commits))
		})
	}
}
