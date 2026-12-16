package native

import (
	"sort"

	"github.com/adaouat/heraut/internal/config"
	"github.com/adaouat/heraut/internal/conventionalcommit"
)

// parsedCommit pairs a rawCommit with its optional conventional-commit metadata.
// parsed is nil when the subject does not conform to the Conventional Commits grammar.
type parsedCommit struct {
	raw    rawCommit
	parsed *conventionalcommit.Commit
	// revertedBy is the commit that reverted this one in the same release; nil when none did.
	revertedBy *rawCommit
}

// group is one classified commit bucket produced by groupCommits for rendering. Groups are
// sorted by order ascending. Commits within each group are scoped-first (scope ascending),
// then unscoped; oldest-first (input order) is the stable tiebreak.
type group struct {
	name    string
	order   int
	commits []parsedCommit
}

// Built-in rendering-only group orders, placed after the config-derived type groups (which
// use commits.types order, or unorderedTypeOrder when a type has no order). These two are
// not commits.types entries — adding them as types would change the verify allow-list — so
// the renderer owns them: revert, and the catch-all for unmatched / non-conventional commits
// (ADR-0033, T132/T134).
const (
	unorderedTypeOrder = 100
	orderRevert        = 102
	orderOther         = 103

	revertGroup = "◀️ Revert"
	otherGroup  = "💼 Other"
)

// groupCommits classifies commits into ordered, scope-sorted groups, driven by config
// (ADR-0033): type groups come from config.EffectiveTypes(userTypes); commits matching
// config.EffectiveExcludes(userExcludes), merge commits, and fixup commits are dropped. A
// commit whose type is not a configured type falls to the built-in revert or catch-all "Other"
// group, so nothing is silently dropped. The input is expected oldest-first; that order is the
// stable within-group tiebreak.
func groupCommits(commits []rawCommit, userTypes []config.TypeRule, userExcludes []config.Exclude) []group {
	typeIndex := buildTypeIndex(config.EffectiveTypes(userTypes))
	excluded := config.NewExcludeMatcher(config.EffectiveExcludes(userExcludes))

	hidden, revertedBy := pairRevertedCommits(commits)

	byName := make(map[string]int)
	var groups []group

	for _, raw := range commits {
		if hidden[raw.Hash] {
			continue
		}
		msg := commitMessage(raw)
		if conventionalcommit.IsMergeCommit(msg) || conventionalcommit.IsFixupCommit(msg) {
			continue
		}
		parsed, _ := conventionalcommit.Parse(msg)

		if excluded.Excluded(raw.Subject, commitTypeOf(parsed)) {
			continue
		}

		name, order := classify(parsed, typeIndex)
		pc := parsedCommit{raw: raw, parsed: parsed, revertedBy: revertedBy[raw.Hash]}
		if idx, ok := byName[name]; ok {
			groups[idx].commits = append(groups[idx].commits, pc)
		} else {
			byName[name] = len(groups)
			groups = append(groups, group{name: name, order: order, commits: []parsedCommit{pc}})
		}
	}

	sort.SliceStable(groups, func(i, j int) bool { return groups[i].order < groups[j].order })
	for i := range groups {
		sortWithinGroup(groups[i].commits)
	}
	return groups
}

// pairRevertedCommits pairs reverts with the commits they undo over every collected commit, before
// merge, fixup and excludes filtering, so an excluded revert still marks its target. It returns the
// hashes to leave out (each revert, plus the reverted side of a re-applied pair, which cancels out)
// and, per reverted commit, the revert to fold into its line.
func pairRevertedCommits(commits []rawCommit) (hidden map[string]bool, revertedBy map[string]*rawCommit) {
	msgs := make([]conventionalcommit.Message, len(commits))
	byHash := make(map[string]*rawCommit, len(commits))
	for i := range commits {
		msgs[i] = conventionalcommit.Message{Hash: commits[i].Hash, Text: commitMessage(commits[i])}
		byHash[commits[i].Hash] = &commits[i]
	}
	hidden = make(map[string]bool)
	revertedBy = make(map[string]*rawCommit)
	for _, p := range conventionalcommit.PairReverts(msgs) {
		hidden[p.Revert] = true
		if p.Reapply {
			hidden[p.Reverted] = true
			continue
		}
		revert := *byHash[p.Revert]
		revertedBy[p.Reverted] = &revert
	}
	return hidden, revertedBy
}

type typeInfo struct {
	label string
	order int
}

// buildTypeIndex maps each effective type name to its section label and display order. A type
// with no render label joins the catch-all "Other" group (matching git-cliff's `.*` parser —
// e.g. the default `build` type), rather than forming a bare capitalized section. An unset order
// sorts a labelled type after the ordered ones (but before the built-in fallbacks).
func buildTypeIndex(types []config.TypeRule) map[string]typeInfo {
	idx := make(map[string]typeInfo, len(types))
	for _, t := range types {
		if t.Render == "" {
			idx[t.Name] = typeInfo{label: otherGroup, order: orderOther}
			continue
		}
		order := unorderedTypeOrder
		if t.Order != nil {
			order = *t.Order
		}
		idx[t.Name] = typeInfo{label: t.Render, order: order}
	}
	return idx
}

// commitTypeOf is the parsed type of a commit, or "" for a message that is not a conventional commit.
func commitTypeOf(parsed *conventionalcommit.Commit) string {
	if parsed == nil {
		return ""
	}
	return parsed.Type
}

// classify returns the group name and order for a commit: its configured type group, or one
// of the built-in fallbacks: revert, then the catch-all "Other". The body is never read
// (ADR-0075); security is a configured type like any other.
func classify(parsed *conventionalcommit.Commit, typeIndex map[string]typeInfo) (string, int) {
	if parsed != nil {
		if ti, ok := typeIndex[parsed.Type]; ok {
			return ti.label, ti.order
		}
	}
	if parsed != nil && parsed.Type == "revert" {
		return revertGroup, orderRevert
	}
	return otherGroup, orderOther
}

// commitMessage builds the full commit message from a rawCommit: subject as line 1, body
// after a blank line when present.
func commitMessage(raw rawCommit) string {
	if raw.Body == "" {
		return raw.Subject
	}
	return raw.Subject + "\n\n" + raw.Body
}

// sortWithinGroup sorts commits in place: scoped commits first (scope ascending), then
// unscoped; the input (oldest-first) order is the stable tiebreak within each bucket.
func sortWithinGroup(commits []parsedCommit) {
	sort.SliceStable(commits, func(i, j int) bool {
		si := commitScope(commits[i])
		sj := commitScope(commits[j])
		hasI := si != ""
		hasJ := sj != ""
		if hasI != hasJ {
			return hasI
		}
		if hasI {
			return si < sj
		}
		return false
	})
}

// commitScope returns the conventional-commit scope for pc, or "" when unavailable.
func commitScope(pc parsedCommit) string {
	if pc.parsed != nil {
		return pc.parsed.Scope
	}
	return ""
}

// overlayAuthorHandles stamps each commit's resolved author handle (sha → handle) onto the grouped
// commits, so the renderer can credit the commit author independently of any associated PR.
func overlayAuthorHandles(groups []group, authors map[string]string) {
	if len(authors) == 0 {
		return
	}
	for gi := range groups {
		for ci := range groups[gi].commits {
			if h, ok := authors[groups[gi].commits[ci].raw.Hash]; ok {
				groups[gi].commits[ci].raw.AuthorHandle = h
			}
			if rb := groups[gi].commits[ci].revertedBy; rb != nil {
				if h, ok := authors[rb.Hash]; ok {
					rb.AuthorHandle = h
				}
			}
		}
	}
}
