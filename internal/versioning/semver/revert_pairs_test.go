package semver_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/adaouat/heraut/internal/config"
	"github.com/adaouat/heraut/internal/testutil"
	"github.com/adaouat/heraut/internal/versioning"
	"github.com/adaouat/heraut/internal/versioning/semver"
)

var (
	hashA = strings.Repeat("a", 40)
	hashB = strings.Repeat("b", 40)
)

func pair(subject string) string { return testutil.RevertedPair(subject, hashA, hashB) }

const allRevertedMsg = "no releasable commits since %s: every commit since then is reverted in the same release\n  - %s (aaaaaaa), reverted by bbbbbbb"

func wantAllReverted(t *testing.T, err error, tag, subject string) {
	t.Helper()
	require.ErrorIs(t, err, versioning.ErrNothingToRelease)
	assert.Equal(t, fmt.Sprintf(allRevertedMsg, tag, subject), err.Error())
}

func TestResolve_RevertedFeatDoesNotBump(t *testing.T) {
	tests := []struct {
		name    string
		log     string
		wantTag string
	}{
		{"reverted feat leaves the fix to bump", testutil.GitLogRecord("fix: y") + pair("feat: x"), "v1.2.1"},
		{"reverted breaking feat leaves the feat to bump", testutil.GitLogRecord("feat: z") + pair("feat!: x"), "v1.3.0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("v1.2.0\n", "", nil)
			mr.QueueResponse(tc.log, "", nil)
			r := semver.New(mr, &config.Config{Versioning: config.Versioning{Strategy: "semver", TagPrefix: strPtr("v")}})

			res, err := r.Resolve()

			require.NoError(t, err)
			assert.Equal(t, tc.wantTag, res.Tag)
		})
	}

	t.Run("only the pair is nothing to release", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse("v1.2.0\n", "", nil)
		mr.QueueResponse(pair("feat: x"), "", nil)
		r := semver.New(mr, &config.Config{Versioning: config.Versioning{Strategy: "semver", TagPrefix: strPtr("v")}})

		_, err := r.Resolve()

		wantAllReverted(t, err, "v1.2.0", "feat: x")
	})
}

func TestResolve_NoReleasableListsOnlyUnpaired(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("v1.2.0\n", "", nil)
	mr.QueueResponse(pair("feat: x")+testutil.GitLogRecord("docs: a"), "", nil)
	cfg := &config.Config{Versioning: config.Versioning{
		Strategy:  "semver",
		TagPrefix: strPtr("v"),
		Bump:      &config.BumpConfig{Overrides: []config.BumpRule{{Type: "docs", Bump: "none"}}},
	}}

	_, err := semver.New(mr, cfg).Resolve()

	require.ErrorIs(t, err, versioning.ErrNothingToRelease)
	assert.Contains(t, err.Error(), "1 commit(s)")
	assert.Contains(t, err.Error(), "docs: a")
	assert.NotContains(t, err.Error(), "feat: x")
}

func TestResolve_AllRevertedOnEveryPath(t *testing.T) {
	tests := []struct {
		name      string
		responses []string
		setup     func(*semver.Resolver)
		tag       string
	}{
		{
			name:      "maintenance line",
			responses: []string{"v1.3.1\n", pair("feat: x")},
			setup: func(r *semver.Resolver) {
				rg := semver.RangeFrom(config.BranchRange{Major: 1, Minor: u64(3)}, "release/1.3")
				r.SetMaintenanceRange(&rg)
			},
			tag: "v1.3.1",
		},
		{
			name:      "pre-release since the last final",
			responses: []string{"v1.3.0\n", pair("feat: x")},
			setup:     func(r *semver.Resolver) { r.SetPreRelease("rc") },
			tag:       "v1.3.0",
		},
		{
			name: "pre-release re-cut since its previous tag",
			responses: []string{
				"v1.4.0-beta.1\nv1.3.0\n", testutil.GitLogRecord("feat: x"),
				"v1.4.0-beta.1\nv1.3.0\n", pair("fix: y"),
			},
			setup: func(r *semver.Resolver) { r.SetPreRelease("beta") },
			tag:   "v1.4.0-beta.1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			for _, out := range tc.responses {
				mr.QueueResponse(out, "", nil)
			}
			r := semver.New(mr, &config.Config{Versioning: config.Versioning{Strategy: "semver", TagPrefix: strPtr("v")}})
			tc.setup(r)

			_, err := r.Resolve()

			require.ErrorIs(t, err, versioning.ErrNothingToRelease)
			assert.Contains(t, err.Error(), "every commit since then is reverted in the same release")
		})
	}
}

func TestResolveFixed_AllRevertedSinceThePreviousTag(t *testing.T) {
	r, mr := fixedResolver(t, semverCfg(), "7.8.0", "rc", "v7.8.0-rc.1\nv7.7.0\n", "v7.8.0-rc.1\nv7.7.0\n")
	mr.QueueResponse(pair("feat: x"), "", nil)

	_, err := r.Resolve()

	wantAllReverted(t, err, "v7.8.0-rc.1", "feat: x")
}
