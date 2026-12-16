package versioning

import (
	"fmt"
	"strings"

	"github.com/adaouat/heraut/internal/conventionalcommit"
	"github.com/adaouat/heraut/internal/port"
)

const shortHashLen = 7

// Commits is the range a release covers, with the commits that cancel each other out set aside.
type Commits struct {
	// Messages are the full messages of the unpaired commits, newest first (git log order).
	Messages []string
	// Total is every commit in the range, paired or not.
	Total int

	pairs   []conventionalcommit.Pair
	subject map[string]string
}

// CommitsSince reads the commits in ref..HEAD and leaves out every revert and the commit it undoes.
func CommitsSince(runner port.Runner, ref string) (Commits, error) {
	stdout, _, err := runner.Run("git", "log", ref+"..HEAD", "--format=%H%x01%B%x00")
	if err != nil {
		return Commits{}, fmt.Errorf("reading git log: %w", err)
	}

	var newestFirst []conventionalcommit.Message
	for _, record := range strings.Split(stdout, "\x00") {
		record = strings.TrimSpace(record)
		if record == "" {
			continue
		}
		hash, text, _ := strings.Cut(record, "\x01")
		newestFirst = append(newestFirst, conventionalcommit.Message{
			Hash: strings.TrimSpace(hash),
			Text: strings.TrimSpace(text),
		})
	}

	oldestFirst := make([]conventionalcommit.Message, len(newestFirst))
	for i, m := range newestFirst {
		oldestFirst[len(newestFirst)-1-i] = m
	}
	pairs := conventionalcommit.PairReverts(oldestFirst)

	paired := make(map[string]bool, 2*len(pairs))
	for _, p := range pairs {
		paired[p.Reverted] = true
		paired[p.Revert] = true
	}
	c := Commits{Total: len(newestFirst), pairs: pairs, subject: make(map[string]string, len(newestFirst))}
	for _, m := range newestFirst {
		c.subject[m.Hash] = firstLine(m.Text)
		if !paired[m.Hash] {
			c.Messages = append(c.Messages, m.Text)
		}
	}
	return c, nil
}

// AllRevertedError is the "nothing to release" error for a range whose every commit is paired, apart
// from merge and fixup commits (changelogs skip those); nil otherwise, including for an empty range.
func (c Commits) AllRevertedError(ref string) error {
	if c.Total == 0 || len(c.pairs) == 0 {
		return nil
	}
	for _, m := range c.Messages {
		if !conventionalcommit.IsMergeCommit(m) && !conventionalcommit.IsFixupCommit(m) {
			return nil
		}
	}
	lines := make([]string, len(c.pairs))
	for i, p := range c.pairs {
		lines[i] = fmt.Sprintf("  - %s (%s), reverted by %s", c.subject[p.Reverted], shortHash(p.Reverted), shortHash(p.Revert))
	}
	return NothingToReleasef(
		"no releasable commits since %s: every commit since then is reverted in the same release\n%s",
		ref, strings.Join(lines, "\n"),
	)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func shortHash(h string) string {
	if len(h) > shortHashLen {
		return h[:shortHashLen]
	}
	return h
}
