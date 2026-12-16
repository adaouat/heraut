package native

import (
	"strings"
	"testing"
	"time"

	"github.com/adaouat/heraut/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rc builds a rawCommit fixture for groupCommits tests. The hash identifies commits in
// ordering assertions.
func rc(hash, subject, body string) rawCommit {
	return rawCommit{
		Hash:    hash,
		Author:  "Test Author",
		Email:   "test@example.com",
		Date:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Subject: subject,
		Body:    body,
	}
}

func ptr(n int) *int { return &n }

// TestGroupCommits_DefaultTaxonomy exercises the default type set (config.EffectiveTypes(nil))
// plus the built-in security / revert / catch-all fallbacks. Under ADR-0033 classification is
// by exact parsed type: `build` has no render label so it joins the catch-all "💼 Other" group
// (matching git-cliff's `.*` parser), and a non-default type (e.g. `doc`, `wip`) falls to the
// fallbacks rather than matching a `^doc` prefix.
func TestGroupCommits_DefaultTaxonomy(t *testing.T) {
	tests := []struct {
		name      string
		subject   string
		body      string
		wantGroup string
		wantOrder int
	}{
		{"feat → Features", "feat: add login", "", "🚀 Features", 0},
		{"feat(scope) → Features", "feat(auth): add login", "", "🚀 Features", 0},
		{"fix → Bug Fixes", "fix: correct typo", "", "🐛 Bug Fixes", 1},
		{"refactor → Refactor", "refactor: simplify logic", "", "🚜 Refactor", 3},
		{"docs → Documentation", "docs: add API guide", "", "📚 Documentation", 4},
		{"perf → Performance", "perf: speed up query", "", "⚡ Performance", 5},
		{"style → Styling", "style: format code", "", "🎨 Styling", 6},
		{"test → Testing", "test: add unit tests", "", "🧪 Testing", 7},
		{"chore → Miscellaneous Tasks", "chore: update lock", "", "⚙️ Miscellaneous Tasks", 8},
		{"ci → Miscellaneous Tasks", "ci: update pipeline", "", "⚙️ Miscellaneous Tasks", 8},
		{"build (no render) → Other", "build: compile", "", "💼 Other", 103},
		{"security → Security", "security: patch the token leak", "", "🛡️ Security", 2},
		{"security(scope) → Security", "security(auth): rotate the signing key", "", "🛡️ Security", 2},
		{
			// ADR-0075: the body is never read, so a "security" mention no longer files a commit
			// of an unconfigured type (here "wip") under Security.
			name:      "non-type subject + security body → Other",
			subject:   "wip: experiment",
			body:      "this addresses a security vulnerability",
			wantGroup: "💼 Other",
			wantOrder: 103,
		},
		{"revert → Revert (a built-in type)", "revert: revert feat x", "", "◀️ Revert", 9},
		{"git revert subject → Revert", `Revert "feat: add login"`, "This reverts commit 0123abc.", "◀️ Revert", 9},
		{"git reapply subject → the reapplied type", `Reapply "feat: add login"`, "", "🚀 Features", 0},
		{"unknown type → Other", "wip: half-done", "", "💼 Other", 103},
		{"non-conventional → Other", "just a plain commit message", "", "💼 Other", 103},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			commit := rc("abc1234", tc.subject, tc.body)
			groups := groupCommits([]rawCommit{commit}, nil, nil)
			require.Len(t, groups, 1, "expected exactly one group")
			assert.Equal(t, tc.wantGroup, groups[0].name)
			assert.Equal(t, tc.wantOrder, groups[0].order)
			require.Len(t, groups[0].commits, 1)
			assert.Equal(t, commit, groups[0].commits[0].raw)
		})
	}
}

// A config that removes the revert type still renders revert commits in the Revert section, after
// the configured types.
func TestGroupCommits_RevertFallbackWhenTheTypeIsRemoved(t *testing.T) {
	commit := rc("abc1234", "revert: revert feat x", "")
	groups := groupCommits([]rawCommit{commit}, []config.TypeRule{{Name: "revert", Remove: true}}, nil)
	require.Len(t, groups, 1)
	assert.Equal(t, "◀️ Revert", groups[0].name)
	assert.Equal(t, 102, groups[0].order)
}

// TestGroupCommits_DefaultExcludes verifies the built-in exclude set (heraut release commits
// + dependency / PR-merge noise) drops commits before classification.
func TestGroupCommits_DefaultExcludes(t *testing.T) {
	tests := []struct {
		name    string
		subject string
	}{
		{"chore(release): excluded", "chore(release): v1.2.3"},
		{"chore(deps): excluded", "chore(deps): bump foo from 1.0 to 1.1"},
		{"chore(deps-dev): excluded", "chore(deps-dev): bump bar"},
		{"chore(pr): excluded", "chore(pr): merge pr"},
		{"chore(pull): excluded", "chore(pull): merge pull request"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			groups := groupCommits([]rawCommit{rc("skip1", tc.subject, "")}, nil, nil)
			assert.Empty(t, groups, "excluded commit should produce no groups")
		})
	}
}

func TestGroupCommits_MergeAndFixupExcluded(t *testing.T) {
	tests := []struct {
		name    string
		subject string
	}{
		{"merge branch", "Merge branch 'feature/foo' into main"},
		{"merge pull request", "Merge pull request #123 from user/branch"},
		{"merge remote-tracking branch", "Merge remote-tracking branch 'origin/main'"},
		{"fixup commit", "fixup! feat: something"},
		{"squash commit", "squash! fix: the thing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			groups := groupCommits([]rawCommit{rc("m1", tc.subject, "")}, nil, nil)
			assert.Empty(t, groups)
		})
	}
}

// TestGroupCommits_ExcludesBeforeClassification verifies excluded commits are dropped even
// though their type (chore) is otherwise a valid group.
func TestGroupCommits_ExcludesBeforeClassification(t *testing.T) {
	commits := []rawCommit{
		rc("s1", "chore(release): 1.2.3", ""),   // excluded (default)
		rc("s2", "chore(deps): bump x", ""),     // excluded (default)
		rc("k1", "chore: update toolchain", ""), // kept → Miscellaneous Tasks
	}
	groups := groupCommits(commits, nil, nil)
	require.Len(t, groups, 1)
	assert.Equal(t, "⚙️ Miscellaneous Tasks", groups[0].name)
	require.Len(t, groups[0].commits, 1)
	assert.Equal(t, "k1", groups[0].commits[0].raw.Hash)
}

// TestGroupCommits_SecurityBodyOnlyForUnmatchedType verifies a commit whose type IS a
// configured type is grouped by type, not reclassified by the security body-rule.
func TestGroupCommits_SecurityBodyOnlyForUnmatchedType(t *testing.T) {
	commit := rc("ci1", "ci: update pipeline", "fix a security issue")
	groups := groupCommits([]rawCommit{commit}, nil, nil)
	require.Len(t, groups, 1)
	assert.Equal(t, "⚙️ Miscellaneous Tasks", groups[0].name,
		"security body-rule must not override a configured type")
}

// TestGroupCommits_GroupDisplayOrder verifies groups sort by display order ascending.
func TestGroupCommits_GroupDisplayOrder(t *testing.T) {
	commits := []rawCommit{
		rc("r1", "revert: something", ""),    // order 102
		rc("f1", "feat: something", ""),      // order 0
		rc("x1", "fix: something", ""),       // order 1
		rc("rf1", "refactor: something", ""), // order 3
	}
	groups := groupCommits(commits, nil, nil)
	require.Len(t, groups, 4)
	assert.Equal(t, "🚀 Features", groups[0].name)
	assert.Equal(t, "🐛 Bug Fixes", groups[1].name)
	assert.Equal(t, "🚜 Refactor", groups[2].name)
	assert.Equal(t, "◀️ Revert", groups[3].name)
}

// TestGroupCommits_DocRefactorDisplayOrder verifies the default order inversion: Refactor
// (order 3) before Documentation (order 4).
func TestGroupCommits_DocRefactorDisplayOrder(t *testing.T) {
	commits := []rawCommit{
		rc("d1", "docs: update guide", ""),
		rc("rf1", "refactor: clean up", ""),
	}
	groups := groupCommits(commits, nil, nil)
	require.Len(t, groups, 2)
	assert.Equal(t, "🚜 Refactor", groups[0].name, "Refactor (order 3) before Documentation (order 4)")
	assert.Equal(t, "📚 Documentation", groups[1].name)
}

// TestGroupCommits_WithinGroupOrdering verifies the within-group sort: scoped first (scope
// ascending), then unscoped; oldest-first input order is the stable tiebreak.
func TestGroupCommits_WithinGroupOrdering(t *testing.T) {
	commits := []rawCommit{
		rc("c1", "feat: no scope oldest", ""),
		rc("c2", "feat(zed): z scope", ""),
		rc("c3", "feat(alpha): a scope", ""),
		rc("c4", "feat: no scope newer", ""),
	}
	groups := groupCommits(commits, nil, nil)
	require.Len(t, groups, 1)
	got := groups[0].commits
	require.Len(t, got, 4)
	assert.Equal(t, "c3", got[0].raw.Hash, "alpha scope first")
	assert.Equal(t, "c2", got[1].raw.Hash, "zed scope second")
	assert.Equal(t, "c1", got[2].raw.Hash, "oldest unscoped first")
	assert.Equal(t, "c4", got[3].raw.Hash, "newer unscoped last")
}

func TestGroupCommits_EmptyInput(t *testing.T) {
	assert.Empty(t, groupCommits(nil, nil, nil))
	assert.Empty(t, groupCommits([]rawCommit{}, nil, nil))
}

func TestGroupCommits_ParsedCommitFields(t *testing.T) {
	t.Run("conventional commit populates parsed", func(t *testing.T) {
		commit := rc("a1", "feat(auth)!: add SSO", "")
		groups := groupCommits([]rawCommit{commit}, nil, nil)
		require.Len(t, groups, 1)
		require.Len(t, groups[0].commits, 1)
		pc := groups[0].commits[0]
		assert.Equal(t, commit, pc.raw)
		require.NotNil(t, pc.parsed)
		assert.Equal(t, "feat", pc.parsed.Type)
		assert.Equal(t, "auth", pc.parsed.Scope)
		assert.True(t, pc.parsed.Breaking)
	})

	t.Run("non-conventional commit has nil parsed", func(t *testing.T) {
		commit := rc("b1", "just a plain commit message", "")
		groups := groupCommits([]rawCommit{commit}, nil, nil)
		require.Len(t, groups, 1)
		pc := groups[0].commits[0]
		assert.Equal(t, commit, pc.raw)
		assert.Nil(t, pc.parsed)
	})
}

// ── config-driven customization (T132) ───────────────────────────────────────

// TestGroupCommits_CustomTypeRenderAndOrder verifies commits.types overrides a default type's
// label/order and adds a new type, both merged over the defaults.
func TestGroupCommits_CustomTypeRenderAndOrder(t *testing.T) {
	userTypes := []config.TypeRule{
		{Name: "feat", Render: "✨ Cool Stuff", Order: ptr(0)},
		{Name: "deps", Render: "📦 Dependencies", Order: ptr(5)},
	}
	commits := []rawCommit{
		rc("f1", "feat: a feature", ""),
		rc("d1", "deps: bump x", ""),
	}
	groups := groupCommits(commits, userTypes, nil)
	require.Len(t, groups, 2)
	assert.Equal(t, "✨ Cool Stuff", groups[0].name)
	assert.Equal(t, "📦 Dependencies", groups[1].name)
}

// TestGroupCommits_RemovedTypeFallsToOther verifies a removed default type's commits fall to
// the catch-all (no longer a recognized type group).
func TestGroupCommits_RemovedTypeFallsToOther(t *testing.T) {
	userTypes := []config.TypeRule{{Name: "docs", Remove: true}}
	groups := groupCommits([]rawCommit{rc("d1", "docs: a doc", "")}, userTypes, nil)
	require.Len(t, groups, 1)
	assert.Equal(t, "💼 Other", groups[0].name)
}

// TestGroupCommits_UserExcludeByType drops commits of an excluded type, on top of the defaults.
func TestGroupCommits_UserExcludeByType(t *testing.T) {
	excludes := []config.Exclude{{Type: "docs"}}
	commits := []rawCommit{
		rc("d1", "docs: drop me", ""),
		rc("f1", "feat: keep me", ""),
	}
	groups := groupCommits(commits, nil, excludes)
	require.Len(t, groups, 1)
	assert.Equal(t, "🚀 Features", groups[0].name)
}

// TestGroupCommits_UserExcludeByRegex drops commits whose subject matches a regex exclude,
// while the default excludes still apply.
func TestGroupCommits_UserExcludeByRegex(t *testing.T) {
	excludes := []config.Exclude{{Regex: "^wip"}}
	commits := []rawCommit{
		rc("w1", "wip: drop me", ""),
		rc("dp1", "chore(deps): also dropped by default", ""),
		rc("f1", "feat: keep me", ""),
	}
	groups := groupCommits(commits, nil, excludes)
	require.Len(t, groups, 1)
	assert.Equal(t, "🚀 Features", groups[0].name)
}

// TestOverlayAuthorHandles verifies overlayAuthorHandles stamps the resolved handle onto the
// matching commit by SHA, leaving commits without a resolved handle untouched.
func TestOverlayAuthorHandles(t *testing.T) {
	groups := []group{{name: "🚀 Features", order: 0, commits: []parsedCommit{
		parsedFrom("aaaaaaa", "feat: x"),
		parsedFrom("bbbbbbb", "feat: y"),
	}}}
	overlayAuthorHandles(groups, map[string]string{"aaaaaaa": "alice"})
	assert.Equal(t, "alice", groups[0].commits[0].raw.AuthorHandle)
	assert.Equal(t, "", groups[0].commits[1].raw.AuthorHandle, "no handle → empty")
}

// TestGroupCommits_SecurityTypeSitsAfterBugFixes verifies the default section order (ADR-0075):
// Features, Bug Fixes, Security, then Refactor.
func TestGroupCommits_SecurityTypeSitsAfterBugFixes(t *testing.T) {
	commits := []rawCommit{
		rc("rf1", "refactor: clean up", ""),
		rc("s1", "security: patch the token leak", ""),
		rc("x1", "fix: typo", ""),
		rc("f1", "feat: login", ""),
	}
	groups := groupCommits(commits, nil, nil)
	require.Len(t, groups, 4)
	assert.Equal(t, "🚀 Features", groups[0].name)
	assert.Equal(t, "🐛 Bug Fixes", groups[1].name)
	assert.Equal(t, "🛡️ Security", groups[2].name)
	assert.Equal(t, "🚜 Refactor", groups[3].name)
}

// TestGroupCommits_SecurityTypeIsConfigurable verifies the built-in security type merges like any
// other: a user entry replaces it wholesale, and remove:true drops it so the commit falls to Other.
func TestGroupCommits_SecurityTypeIsConfigurable(t *testing.T) {
	commit := rc("s1", "security: patch the token leak", "")

	replaced := groupCommits([]rawCommit{commit}, []config.TypeRule{{Name: "security", Order: ptr(0), Render: "🔒 Vulnerabilities"}}, nil)
	require.Len(t, replaced, 1)
	assert.Equal(t, "🔒 Vulnerabilities", replaced[0].name)
	assert.Equal(t, 0, replaced[0].order)

	removed := groupCommits([]rawCommit{commit}, []config.TypeRule{{Name: "security", Remove: true}}, nil)
	require.Len(t, removed, 1)
	assert.Equal(t, "💼 Other", removed[0].name)
}

func fullHash(c string) string { return strings.Repeat(c, 40) }

// TestGroupCommits_RevertPairs: a revert and the commit it undoes are paired before any
// filtering — the revert is folded into the reverted commit's line, and a re-applied revert
// cancels both.
func TestGroupCommits_RevertPairs(t *testing.T) {
	a, r, b := fullHash("a"), fullHash("b"), fullHash("c")
	gitRevert := func(hash, subject, target string) rawCommit {
		return rc(hash, `Revert "`+subject+`"`, "This reverts commit "+target+".")
	}
	tests := []struct {
		name     string
		commits  []rawCommit
		excludes []config.Exclude
		want     map[string][]string // group name -> hashes
		marked   map[string]string   // reverted hash -> revert hash
	}{
		{
			name:    "git revert marks the feat and hides the revert",
			commits: []rawCommit{rc(a, "feat: add flowers", ""), gitRevert(r, "feat: add flowers", a)},
			want:    map[string][]string{"🚀 Features": {a}},
			marked:  map[string]string{a: r},
		},
		{
			name: "reapply cancels the whole chain",
			commits: []rawCommit{
				rc(a, "feat: add flowers", ""),
				gitRevert(r, "feat: add flowers", a),
				gitRevert(b, `Revert "feat: add flowers"`, r),
			},
			want:   map[string][]string{"🚀 Features": {a}},
			marked: map[string]string{},
		},
		{
			name:    "revert of a commit outside the range stays visible",
			commits: []rawCommit{gitRevert(r, "feat: old", fullHash("9"))},
			want:    map[string][]string{"◀️ Revert": {r}},
			marked:  map[string]string{},
		},
		{
			name:     "excluded revert still marks the feat",
			commits:  []rawCommit{rc(a, "feat: add flowers", ""), gitRevert(r, "feat: add flowers", a)},
			excludes: []config.Exclude{{Regex: "^Revert "}},
			want:     map[string][]string{"🚀 Features": {a}},
			marked:   map[string]string{a: r},
		},
		{
			name:     "excluded reverted commit renders nothing",
			commits:  []rawCommit{rc(a, "feat: add flowers", ""), gitRevert(r, "feat: add flowers", a)},
			excludes: []config.Exclude{{Type: "feat"}},
			want:     map[string][]string{},
			marked:   map[string]string{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			groups := groupCommits(tc.commits, nil, tc.excludes)
			got := map[string][]string{}
			marked := map[string]string{}
			for _, g := range groups {
				for _, c := range g.commits {
					got[g.name] = append(got[g.name], c.raw.Hash)
					if c.revertedBy != nil {
						marked[c.raw.Hash] = c.revertedBy.Hash
					}
				}
			}
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.marked, marked)
		})
	}
}

func TestOverlayAuthorHandles_RevertedBy(t *testing.T) {
	pcm := parsedFrom("aaaaaaa", "feat: x")
	pcm.revertedBy = &rawCommit{Hash: "bbbbbbb"}
	groups := []group{{name: "🚀 Features", commits: []parsedCommit{pcm}}}
	overlayAuthorHandles(groups, map[string]string{"aaaaaaa": "ada", "bbbbbbb": "grace"})
	assert.Equal(t, "ada", groups[0].commits[0].raw.AuthorHandle)
	assert.Equal(t, "grace", groups[0].commits[0].revertedBy.AuthorHandle)
}
