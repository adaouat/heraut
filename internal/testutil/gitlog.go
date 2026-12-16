package testutil

import (
	"fmt"
	"sync/atomic"
)

var gitLogHashes atomic.Uint64

// GitLogRecord is one commit as `git log --format=%H%x01%B%x00` prints it, under a hash that is
// unique across the test binary.
func GitLogRecord(message string) string {
	return fmt.Sprintf("%040x\x01%s\x00", gitLogHashes.Add(1), message)
}

// GitLogRecordAs is GitLogRecord under a given hash.
func GitLogRecordAs(hash, message string) string {
	return hash + "\x01" + message + "\x00"
}

// RevertedPair is the log of a commit and the `git revert` that undoes it, newest first, the way
// git log prints them. The commit has hash revertedHash and the revert hash revertHash.
func RevertedPair(subject, revertedHash, revertHash string) string {
	return GitLogRecordAs(revertHash, "Revert \""+subject+"\"\n\nThis reverts commit "+revertedHash+".\n") +
		GitLogRecordAs(revertedHash, subject)
}
