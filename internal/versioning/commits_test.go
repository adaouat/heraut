package versioning_test

import (
	"errors"
	"testing"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/adaouat/heraut/internal/versioning"
)

const (
	hashFeat   = "aaaaaaa1111111111111111111111111111111aa"
	hashRevert = "bbbbbbb2222222222222222222222222222222bb"
	hashFix    = "ccccccc3333333333333333333333333333333cc"
)

func logRecord(hash, msg string) string { return hash + "\x01" + msg + "\n\x00" }

func revertMsg(subject, hash string) string {
	return subject + "\n\nThis reverts commit " + hash + ".\n"
}

func TestCommitsSince_Args(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil)

	_, err := versioning.CommitsSince(mr, "v1.0.0")
	require.NoError(t, err)

	require.Len(t, mr.Calls, 1)
	assert.Equal(t, "git", mr.Calls[0].Name)
	assert.Equal(t, []string{"log", "v1.0.0..HEAD", "--format=%H%x01%B%x00"}, mr.Calls[0].Args)
}

func TestCommitsSince_Error(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", errors.New("boom"))

	_, err := versioning.CommitsSince(mr, "v1.0.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reading git log")
}

func TestCommitsSince_DropsPairs(t *testing.T) {
	tests := []struct {
		name         string
		stdout       string
		wantMessages []string
		wantTotal    int
	}{
		{
			name: "pair dropped, unpaired kept",
			stdout: logRecord(hashFix, "fix: y") +
				"\n" + logRecord(hashRevert, revertMsg("Revert \"feat: x\"", hashFeat)) +
				"\n" + logRecord(hashFeat, "feat: x"),
			wantMessages: []string{"fix: y"},
			wantTotal:    3,
		},
		{
			name: "no pairs, newest-first",
			stdout: logRecord(hashFix, "fix: y") +
				"\n" + logRecord(hashFeat, "feat: x\n\nbody"),
			wantMessages: []string{"fix: y", "feat: x\n\nbody"},
			wantTotal:    2,
		},
		{
			name:         "empty output",
			stdout:       "",
			wantMessages: nil,
			wantTotal:    0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(tc.stdout, "", nil)

			got, err := versioning.CommitsSince(mr, "v1.0.0")
			require.NoError(t, err)
			assert.Equal(t, tc.wantMessages, got.Messages)
			assert.Equal(t, tc.wantTotal, got.Total)
		})
	}
}

func TestAllRevertedError(t *testing.T) {
	pairOnly := logRecord(hashRevert, revertMsg("Revert \"feat: x\"", hashFeat)) +
		"\n" + logRecord(hashFeat, "feat: x")

	t.Run("only a pair", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse(pairOnly, "", nil)
		c, err := versioning.CommitsSince(mr, "v1.0.0")
		require.NoError(t, err)

		got := c.AllRevertedError("v1.0.0")
		require.Error(t, got)
		assert.ErrorIs(t, got, versioning.ErrNothingToRelease)
		assert.Equal(t, "no releasable commits since v1.0.0: every commit since then is reverted in the same release\n  - feat: x (aaaaaaa), reverted by bbbbbbb", got.Error())
	})

	t.Run("unpaired commit present", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse(logRecord(hashFix, "fix: y")+"\n"+pairOnly, "", nil)
		c, err := versioning.CommitsSince(mr, "v1.0.0")
		require.NoError(t, err)
		assert.NoError(t, c.AllRevertedError("v1.0.0"))
	})

	t.Run("merge and fixup commits do not hide the pair", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse(
			logRecord(hashFix, "Merge pull request #13 from acme/revert-12")+"\n"+
				logRecord("ddddddd4444444444444444444444444444444dd", "fixup! feat: x")+"\n"+pairOnly, "", nil)
		c, err := versioning.CommitsSince(mr, "v1.0.0")
		require.NoError(t, err)

		got := c.AllRevertedError("v1.0.0")
		require.ErrorIs(t, got, versioning.ErrNothingToRelease)
		assert.Equal(t, "no releasable commits since v1.0.0: every commit since then is reverted in the same release\n  - feat: x (aaaaaaa), reverted by bbbbbbb", got.Error())
	})

	t.Run("no commits", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse("", "", nil)
		c, err := versioning.CommitsSince(mr, "v1.0.0")
		require.NoError(t, err)
		assert.NoError(t, c.AllRevertedError("v1.0.0"))
	})
}
