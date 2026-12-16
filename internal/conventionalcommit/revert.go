package conventionalcommit

import (
	"regexp"
	"strings"
)

// Message is a commit as PairReverts sees it: its hash and its full message, subject first.
type Message struct{ Hash, Text string }

// Pair links a revert to the commit it undoes.
type Pair struct {
	Reverted string
	Revert   string
	// Reapply is set when Reverted is itself a revert: the two cancel out and neither renders.
	Reapply bool
}

var (
	revertBodyPattern = regexp.MustCompile(`^This reverts commit ([0-9a-f]{40}|[0-9a-f]{64})(\.|, reversing)`)
	hashPrefixPattern = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

const mergeRevertSuffix = ", reversing"

// revertInfo is what one commit says about itself, computed once.
type revertInfo struct {
	isRevert bool
	bodyHash string // full hash named by git's body line; empty for a merge revert or none
	merge    bool
	parsed   *Commit
}

func inspectRevert(text string) revertInfo {
	var info revertInfo
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for _, line := range lines[1:] {
		m := revertBodyPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		info.isRevert = true
		if m[2] == mergeRevertSuffix {
			info.merge = true
		} else {
			info.bodyHash = m[1]
		}
		break
	}
	if c, err := Parse(text); err == nil {
		info.parsed = c
		if c.Type == "revert" {
			info.isRevert = true
		}
	}
	return info
}

// PairReverts matches every revert in commits (oldest first) with the commit it undoes. A hash
// names its commit wherever it is listed; only the subject link needs the target to come earlier.
// Reverts resolve from the newest back, and a commit already in a pair is never paired again.
// The pairs come in discovery order, newest revert first.
func PairReverts(commits []Message) []Pair {
	infos := make([]revertInfo, len(commits))
	for i, c := range commits {
		infos[i] = inspectRevert(c.Text)
	}

	paired := make([]bool, len(commits))
	var pairs []Pair
	for i := len(commits) - 1; i >= 0; i-- {
		if paired[i] || !infos[i].isRevert {
			continue
		}
		j := resolveRevertTarget(commits, infos, paired, i)
		if j < 0 {
			continue
		}
		paired[i], paired[j] = true, true
		pairs = append(pairs, Pair{Reverted: commits[j].Hash, Revert: commits[i].Hash, Reapply: infos[j].isRevert})
	}
	return pairs
}

func resolveRevertTarget(commits []Message, infos []revertInfo, paired []bool, i int) int {
	if infos[i].merge {
		return -1
	}
	if h := infos[i].bodyHash; h != "" {
		for j := range commits {
			if j != i && commits[j].Hash == h && !paired[j] {
				return j
			}
		}
	}
	c := infos[i].parsed
	if c == nil || c.Type != "revert" {
		return -1
	}
	if j := refsTarget(commits, paired, i, c.Footers); j >= 0 {
		return j
	}
	for j := i - 1; j >= 0; j-- {
		if !paired[j] && strings.TrimSuffix(firstLine(commits[j].Text), "\r") == c.Description {
			return j
		}
	}
	return -1
}

// refsTarget returns the index of the unpaired earlier commit a Refs footer value names by a
// hash prefix, or -1 when no value names exactly one commit of the release.
func refsTarget(commits []Message, paired []bool, i int, footers []Footer) int {
	for _, f := range footers {
		if !strings.EqualFold(f.Token, "Refs") {
			continue
		}
		values := strings.FieldsFunc(f.Value, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		for _, v := range values {
			if !hashPrefixPattern.MatchString(v) {
				continue
			}
			match, count := -1, 0
			for j, c := range commits {
				if j != i && strings.HasPrefix(c.Hash, v) {
					match, count = j, count+1
				}
			}
			if count == 1 && !paired[match] {
				return match
			}
		}
	}
	return -1
}
