package perenv_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/adaouat/heraut/internal/config"
	"github.com/adaouat/heraut/internal/versioning"
	"github.com/adaouat/heraut/internal/versioning/calver"
	"github.com/adaouat/heraut/internal/versioning/perenv"
	"github.com/adaouat/heraut/internal/versioning/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fixedNow(year int, month time.Month, day int) func() time.Time {
	return func() time.Time {
		return time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
	}
}

// semverCalc builds a SemVer VersionCalculator (runner not needed for BumpAuto).
func semverCalc(initialVersion string) perenv.VersionCalculator {
	cfg := &config.Config{
		Versioning: config.Versioning{InitialVersion: initialVersion},
	}
	return semver.New(nil, cfg)
}

// calverCalc builds a CalVer VersionCalculator (runner not needed for BumpFromDate).
func calverCalc(format string, now func() time.Time) perenv.VersionCalculator {
	cfg := &config.Config{
		Versioning: config.Versioning{Format: format},
	}
	return calver.New(nil, cfg, now)
}

// ---- Auto mode: SemVer backend ----

func TestResolve_Auto_Semver_NoTags_InitialVersion(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git tag -l dev/*  → no tags

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "0.1.0", result.Version)
	assert.Equal(t, "dev/0.1.0", result.Tag)
	assert.Equal(t, "", result.CurrentTag)

	// Only the tag list call; no git log since there are no existing tags.
	require.Len(t, mr.Calls, 1)
	assert.Equal(t, []string{"tag", "-l", "dev/*", "--sort=-version:refname"}, mr.Calls[0].Args)
}

func TestResolve_Auto_Semver_BumpMinor(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.3\ndev/1.0.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat: add new endpoint\x000000000000000000000000000000000000000002\x01fix: typo\x00", "", nil)

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "1.3.0", result.Version)
	assert.Equal(t, "dev/1.3.0", result.Tag)
	assert.Equal(t, "dev/1.2.3", result.CurrentTag)

	require.Len(t, mr.Calls, 2)
	assert.Equal(t, []string{"log", "dev/1.2.3..HEAD", "--format=%H%x01%B%x00"}, mr.Calls[1].Args)
}

func TestResolve_Auto_Semver_BumpMajor_Breaking(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.0.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: breaking change\x00", "", nil)

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "2.0.0", result.Version)
	assert.Equal(t, "dev/2.0.0", result.Tag)
}

func TestResolve_Auto_Semver_NoCommitsSinceTag_Error(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.0.0\n", "", nil)
	mr.QueueResponse("", "", nil) // empty git log

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no commits")
}

// Custom tag format: {version}/dev
func TestResolve_Auto_Semver_CustomTagFormat(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("1.0.0/dev\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: bugfix\x00", "", nil)

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "{version}/dev"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "1.0.1", result.Version)
	assert.Equal(t, "1.0.1/dev", result.Tag)
}

// A pre-release tag (e.g. "dev/1.3.0-rc.1") can sort above its release under git's
// default version:refname order without versionsort.suffix configured.
// tagfmt.ParseVersion happily captures "1.3.0-rc.1" as {version}, but BumpVersion
// cannot parse its "0-rc" patch component. Mirrors the skip policy
// semver.resolveAuto applies for the plain semver strategy (T92).
func TestResolve_Auto_Semver_SkipsPrereleaseTag(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.3.0-rc.1\ndev/1.2.3\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: bugfix\x00", "", nil)

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "1.2.4", result.Version)
	assert.Equal(t, "dev/1.2.4", result.Tag)
	assert.Equal(t, "dev/1.2.3", result.CurrentTag)

	require.Len(t, mr.Calls, 2)
	assert.Equal(t, []string{"log", "dev/1.2.3..HEAD", "--format=%H%x01%B%x00"}, mr.Calls[1].Args)
}

// ---- Auto mode: CalVer backend ----

func TestResolve_Auto_Calver_NoTags_FirstRelease(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git tag -l dev/*  → no tags

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "calver-per-env",
			Format:   "YYYY.MM.PATCH",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "2026.05.0", result.Version)
	assert.Equal(t, "dev/2026.05.0", result.Tag)
	assert.Equal(t, "", result.CurrentTag)

	// Only the tag list; no git log for calver.
	require.Len(t, mr.Calls, 1)
	assert.Equal(t, []string{"tag", "-l", "dev/*", "--sort=-version:refname"}, mr.Calls[0].Args)
}

func TestResolve_Auto_Calver_SamePeriod_PatchIncrement(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/2026.05.1\ndev/2026.05.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: a\n\x00", "", nil) // git log <current>..HEAD: one new commit

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "calver-per-env",
			Format:   "YYYY.MM.PATCH",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "2026.05.2", result.Version)
	assert.Equal(t, "dev/2026.05.2", result.Tag)
	assert.Equal(t, "dev/2026.05.1", result.CurrentTag)
}

func TestResolve_Auto_Calver_NewPeriod_PatchReset(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/2026.04.5\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: a\n\x00", "", nil) // git log <current>..HEAD: one new commit

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "calver-per-env",
			Format:   "YYYY.MM.PATCH",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 1)))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "2026.05.0", result.Version)
	assert.Equal(t, "dev/2026.05.0", result.Tag)
}

// ---- Promote mode ----

// backends is used to run promote scenarios against both SemVer and CalVer.
// promote mode never calls the calculator, so the backend choice only verifies
// that perenv.Resolver accepts either VersionCalculator implementation.
var promoteBackends = []struct {
	name     string
	strategy string
	calc     perenv.VersionCalculator
	envs     map[string]config.Environment
	srcTag   string // git tag -l response for source env
	dstTag   string // candidate rendered for destination
	bareVer  string // bare version from srcTag
}{
	{
		name:     "semver backend",
		strategy: "semver-per-env",
		calc:     semverCalc("0.1.0"),
		envs: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
		srcTag:  "dev/1.2.3",
		dstTag:  "prod/1.2.3",
		bareVer: "1.2.3",
	},
	{
		name:     "calver backend",
		strategy: "calver-per-env",
		calc:     calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)),
		envs: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
		srcTag:  "dev/2026.05.3",
		dstTag:  "prod/2026.05.3",
		bareVer: "2026.05.3",
	},
}

func TestResolve_Promote_HappyPath(t *testing.T) {
	for _, b := range promoteBackends {
		t.Run(b.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(b.srcTag+"\n", "", nil) // git tag -l dev/*
			mr.QueueResponse("", "", nil)            // git tag -l <candidateTag> → does not exist
			mr.QueueResponse("", "", nil)            // git tag -l prod/* → no dest tags yet

			cfg := &config.Config{
				Versioning: config.Versioning{
					Strategy: b.strategy,
					Format:   "YYYY.MM.PATCH",
				},
				Environments: b.envs,
			}

			r := perenv.New(mr, cfg, "prod", false, b.calc)
			result, err := r.Resolve()
			require.NoError(t, err)

			assert.Equal(t, b.bareVer, result.Version)
			assert.Equal(t, b.dstTag, result.Tag)
			assert.Equal(t, "", result.CurrentTag) // no prior dest tag
		})
	}
}

// TestResolve_Promote_SkipsPrereleaseSourceTag covers T226: promotion must apply the same
// pre-release skip policy resolveAuto already applies (TestResolve_Auto_Semver_SkipsPrereleaseTag)
// so a pre-release tag sorting first in the source environment (e.g. "dev/1.3.0-rc.1") is never
// promoted — it is not a tag resolveAuto itself would ever have selected as a release candidate.
func TestResolve_Promote_SkipsPrereleaseSourceTag(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.3.0-rc.1\ndev/1.2.3\n", "", nil) // git tag -l dev/* (pre-release sorts first)
	mr.QueueResponse("", "", nil)                            // git tag -l prod/1.2.3 → does not exist
	mr.QueueResponse("", "", nil)                            // git tag -l prod/* → no dest tags yet

	cfg := &config.Config{
		Versioning: config.Versioning{Strategy: "semver-per-env"},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "1.2.3", result.Version)
	assert.Equal(t, "prod/1.2.3", result.Tag)
}

func TestResolve_Promote_E001_NoForce(t *testing.T) {
	for _, b := range promoteBackends {
		t.Run(b.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(b.srcTag+"\n", "", nil) // git tag -l dev/*
			mr.QueueResponse(b.dstTag+"\n", "", nil) // git tag -l <candidateTag> → exists!

			cfg := &config.Config{
				Versioning: config.Versioning{
					Strategy: b.strategy,
					Format:   "YYYY.MM.PATCH",
				},
				Environments: b.envs,
			}

			r := perenv.New(mr, cfg, "prod", false, b.calc)
			_, err := r.Resolve()
			require.Error(t, err)
			assert.True(t, errors.Is(err, perenv.ErrTargetExists), "expected ErrTargetExists, got: %v", err)
		})
	}
}

// E001 is never bypassed (ADR-0081): forcing it could only push a changelog commit and then fail at
// git tag, since the tag exists.
func TestResolve_Promote_E001_ForceDoesNotBypass(t *testing.T) {
	for _, b := range promoteBackends {
		t.Run(b.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(b.srcTag+"\n", "", nil) // git tag -l dev/*
			mr.QueueResponse(b.dstTag+"\n", "", nil) // git tag -l <candidateTag> → exists

			cfg := &config.Config{
				Versioning: config.Versioning{
					Strategy: b.strategy,
					Format:   "YYYY.MM.PATCH",
				},
				Environments: b.envs,
			}

			r := perenv.New(mr, cfg, "prod", true, b.calc)
			_, err := r.Resolve()
			assert.ErrorIs(t, err, perenv.ErrTargetExists)
		})
	}
}

func TestResolve_Promote_E002_NoForce(t *testing.T) {
	tests := []struct {
		name     string
		strategy string
		calc     perenv.VersionCalculator
		envs     map[string]config.Environment
		srcTag   string
		dstTag   string // candidate tag
		aheadTag string // destination's current tag (> candidate)
	}{
		{
			name:     "semver backend",
			strategy: "semver-per-env",
			calc:     semverCalc("0.1.0"),
			envs: map[string]config.Environment{
				"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
				"prod": {Bump: "promote", TagFormat: "prod/{version}"},
			},
			srcTag:   "dev/1.2.3",
			dstTag:   "prod/1.2.3",
			aheadTag: "prod/1.2.4",
		},
		{
			name:     "calver backend",
			strategy: "calver-per-env",
			calc:     calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)),
			envs: map[string]config.Environment{
				"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
				"prod": {Bump: "promote", TagFormat: "prod/{version}"},
			},
			srcTag:   "dev/2026.05.3",
			dstTag:   "prod/2026.05.3",
			aheadTag: "prod/2026.05.4",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(tc.srcTag+"\n", "", nil)   // git tag -l dev/* → src
			mr.QueueResponse("", "", nil)               // git tag -l <candidateTag> → not exist
			mr.QueueResponse(tc.aheadTag+"\n", "", nil) // git tag -l prod/* → dest is ahead

			cfg := &config.Config{
				Versioning: config.Versioning{
					Strategy: tc.strategy,
					Format:   "YYYY.MM.PATCH",
				},
				Environments: tc.envs,
			}

			r := perenv.New(mr, cfg, "prod", false, tc.calc)
			_, err := r.Resolve()
			require.Error(t, err)
			assert.True(t, errors.Is(err, perenv.ErrDestinationAhead), "expected ErrDestinationAhead, got: %v", err)
		})
	}
}

func TestResolve_Promote_E002_Force_Bypasses(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.3\n", "", nil)  // git tag -l dev/*
	mr.QueueResponse("", "", nil)             // git tag -l prod/1.2.3 → not exist
	mr.QueueResponse("prod/1.2.4\n", "", nil) // git tag -l prod/* → dest is ahead

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "prod", true, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)
	assert.Equal(t, "prod/1.2.3", result.Tag)
}

func TestResolve_Promote_E003_NoSourceTags(t *testing.T) {
	for _, b := range promoteBackends {
		t.Run(b.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("", "", nil) // git tag -l dev/* → no source tags

			cfg := &config.Config{
				Versioning: config.Versioning{
					Strategy: b.strategy,
					Format:   "YYYY.MM.PATCH",
				},
				Environments: b.envs,
			}

			// force=true has no effect on E003
			r := perenv.New(mr, cfg, "prod", true, b.calc)
			_, err := r.Resolve()
			require.Error(t, err)
			assert.True(t, errors.Is(err, perenv.ErrNoSourceTags), "expected ErrNoSourceTags, got: %v", err)
		})
	}
}

// ---- Rich promotion error messages (T30 / ADR-0007) ----

func TestPromotionError_E001_RichMessage(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.0.2\n", "", nil)  // git tag -l dev/*
	mr.QueueResponse("prod/1.0.2\n", "", nil) // git tag -l prod/1.0.2 → already exists

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrTargetExists), "sentinel preserved: %v", err)

	var pe *perenv.PromotionError
	require.True(t, errors.As(err, &pe), "expected *PromotionError, got: %T", err)

	msg := err.Error()
	assert.Contains(t, msg, "error[E001]")
	assert.Contains(t, msg, "dev/1.0.2")
	assert.Contains(t, msg, "prod/1.0.2")
	assert.Contains(t, msg, "already exists")
	assert.Contains(t, msg, "git tag -d prod/1.0.2")
	assert.NotContains(t, msg, "--force", "E001 cannot be forced, so the message never suggests it")
	assert.True(t, strings.HasSuffix(msg, "Then run the release again."),
		"the message ends with a sentence, not a bare command the error panel would put a period on: %q", msg)
}

func TestPromotionError_E002_RichMessage(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.0.2\n", "", nil)  // git tag -l dev/*
	mr.QueueResponse("", "", nil)             // git tag -l prod/1.0.2 → not exist
	mr.QueueResponse("prod/1.0.3\n", "", nil) // git tag -l prod/* → dest is ahead

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrDestinationAhead), "sentinel preserved: %v", err)

	var pe *perenv.PromotionError
	require.True(t, errors.As(err, &pe), "expected *PromotionError, got: %T", err)

	msg := err.Error()
	assert.Contains(t, msg, "error[E002]")
	assert.Contains(t, msg, "dev/1.0.2")
	assert.Contains(t, msg, "prod/1.0.3")
	assert.Contains(t, msg, "regression")
	assert.Contains(t, msg, "backwards")
	assert.True(t, strings.HasSuffix(msg, "· To bypass this check, add --force (heraut release --env prod --force)"),
		"the message ends with a sentence, not a bare command the error panel would put a period on: %q", msg)
}

// TestPromotionError_E002_SourceTagFormatNeedsBuildID_SuggestionDegradesGracefully is T313: when
// the source environment's tag_format contains {build}, the E002 hint's suggested-tag render
// fails (tagfmt.ErrBuildIDRequired — nothing carries a build ID across a promotion), and the
// hint must degrade to a placeholder instead of silently printing an empty tag name.
func TestPromotionError_E002_SourceTagFormatNeedsBuildID_SuggestionDegradesGracefully(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.0.2+5\n", "", nil) // git tag -l dev/*+* → src (build-ID-carrying format)
	mr.QueueResponse("", "", nil)              // git tag -l prod/1.0.2 → candidate doesn't exist
	mr.QueueResponse("prod/1.0.3\n", "", nil)  // git tag -l prod/* → dest is ahead

	cfg := &config.Config{
		Versioning: config.Versioning{Strategy: "semver-per-env"},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}+{build}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrDestinationAhead), "sentinel preserved: %v", err)

	msg := err.Error()
	assert.Contains(t, msg, "error[E002]")
	assert.Contains(t, msg, "<no suggested tag — dev's tag_format needs a build ID>")
	assert.NotContains(t, msg, "git tag  <commit-sha>", "must never print an empty tag name (note the double space)")
}

func TestPromotionError_E003_RichMessage(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git tag -l dev/* → no source tags

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "prod", true, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrNoSourceTags), "sentinel preserved: %v", err)

	var pe *perenv.PromotionError
	require.True(t, errors.As(err, &pe), "expected *PromotionError, got: %T", err)

	msg := err.Error()
	assert.Contains(t, msg, "error[E003]")
	assert.Contains(t, msg, "prod")
	assert.Contains(t, msg, "dev/*")
	assert.Contains(t, msg, "heraut release --env dev")
	assert.Contains(t, msg, "--force cannot bypass")
}

// ---- source: field resolution ----

func TestResolve_Source_Explicit_Override(t *testing.T) {
	mr := exectest.NewMockRunner()
	// preprod is explicit source for prod; preprod has auto tags
	mr.QueueResponse("preprod/1.5.0\n", "", nil) // git tag -l preprod/*
	mr.QueueResponse("", "", nil)                // git tag -l prod/1.5.0 → not exist
	mr.QueueResponse("", "", nil)                // git tag -l prod/* → no dest tags

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":     {Bump: "auto", TagFormat: "dev/{version}"},
			"preprod": {Bump: "promote", TagFormat: "preprod/{version}", Source: "dev"},
			"prod":    {Bump: "promote", TagFormat: "prod/{version}", Source: "preprod"},
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "1.5.0", result.Version)
	assert.Equal(t, "prod/1.5.0", result.Tag)
	// Source was preprod, so we listed preprod/* tags
	assert.Equal(t, []string{"tag", "-l", "preprod/*", "--sort=-version:refname"}, mr.Calls[0].Args)
}

func TestResolve_Source_Default_SingleAutoEnv(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/2.0.0\n", "", nil) // git tag -l dev/*
	mr.QueueResponse("", "", nil)            // git tag -l prod/2.0.0 → not exist
	mr.QueueResponse("", "", nil)            // git tag -l prod/* → no dest tags

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
			// no source: → defaults to single auto env (dev)
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "2.0.0", result.Version)
	assert.Equal(t, "prod/2.0.0", result.Tag)
	assert.Equal(t, []string{"tag", "-l", "dev/*", "--sort=-version:refname"}, mr.Calls[0].Args)
}

func TestResolve_Source_Ambiguity_Error(t *testing.T) {
	mr := exectest.NewMockRunner()
	// No mock responses needed — error before git calls.

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev1": {Bump: "auto", TagFormat: "dev1/{version}"},
			"dev2": {Bump: "auto", TagFormat: "dev2/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
			// no source: → ambiguous (two auto envs)
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ambig")
	assert.Len(t, mr.Calls, 0) // no git calls before error
}

func TestResolve_Source_SelfReference_Error(t *testing.T) {
	mr := exectest.NewMockRunner()

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}", Source: "prod"}, // self-reference
		},
	}

	r := perenv.New(mr, cfg, "prod", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
}

// ---- Error paths ----

func TestResolve_UnknownEnvironment_Error(t *testing.T) {
	mr := exectest.NewMockRunner()

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "staging", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "staging")
	var sel *perenv.EnvSelectionError
	require.ErrorAs(t, err, &sel)
	assert.Equal(t, "staging", sel.Env)
	assert.Equal(t, `environment "staging" not found in config`, err.Error())
}

func TestResolve_MissingEnvironment_IsEnvRequired(t *testing.T) {
	cfg := &config.Config{
		Versioning:   config.Versioning{Strategy: "semver-per-env"},
		Environments: map[string]config.Environment{"dev": {Bump: "auto", TagFormat: "dev/{version}"}},
	}

	r := perenv.New(exectest.NewMockRunner(), cfg, "", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	var sel *perenv.EnvSelectionError
	require.ErrorAs(t, err, &sel)
	assert.Empty(t, sel.Env)
	assert.Equal(t, "semver-per-env", sel.Strategy)
	assert.Equal(t, "--env is required for semver-per-env strategy", err.Error())
}

func TestResolve_UnknownBumpMode_Error(t *testing.T) {
	mr := exectest.NewMockRunner()

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "rollback", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rollback")
}

// TestResolve_TopLevelTagFormat verifies that versioning.tag_format is used as a
// fallback when individual environments do not define their own tag_format.
// This is the common pattern: one tag_format for all envs, per-env overrides optional.
func TestResolve_TopLevelTagFormat_Auto(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git tag -l dev/*  → no tags

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy:  "semver-per-env",
			TagFormat: "{env}/{version}", // top-level; env has no override
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto"}, // no TagFormat here
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	result, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "0.1.0", result.Version)
	assert.Equal(t, "dev/0.1.0", result.Tag)
	assert.Equal(t, []string{"tag", "-l", "dev/*", "--sort=-version:refname"}, mr.Calls[0].Args)
}

func TestResolve_GitTagListError(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "fatal: not a git repo", fmt.Errorf("exit 128"))

	cfg := &config.Config{
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}

	r := perenv.New(mr, cfg, "dev", false, semverCalc("0.1.0"))
	_, err := r.Resolve()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "listing")
}

// ---- SemVer §11 ordering (ADR-0064) ----

func semverPerEnvCfg() *config.Config {
	return &config.Config{
		Versioning: config.Versioning{Strategy: "semver-per-env"},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}
}

func TestResolve_Auto_Semver_OrdersTagsBySemverPrecedence(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.3\ndev/1.10.0\n", "", nil) // out of order
	mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: bugfix\x00", "", nil)

	result, err := perenv.New(mr, semverPerEnvCfg(), "dev", false, semverCalc("0.1.0")).Resolve()
	require.NoError(t, err)
	assert.Equal(t, "dev/1.10.0", result.CurrentTag)
	assert.Equal(t, "1.10.1", result.Version)
}

func TestResolve_Promote_Semver_PicksHighestSourceRelease(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.3\ndev/1.10.0\n", "", nil) // source, out of order
	mr.QueueResponse("", "", nil)                        // candidate prod/1.10.0 does not exist
	mr.QueueResponse("", "", nil)                        // no dest tags

	result, err := perenv.New(mr, semverPerEnvCfg(), "prod", false, semverCalc("0.1.0")).Resolve()
	require.NoError(t, err)
	assert.Equal(t, "prod/1.10.0", result.Tag)
}

// Before ADR-0064, compareVersionStrings read "1.2.4+7" as 1.2.0 ("4+7" is not an int), so a
// destination ahead of the candidate slipped past E002.
func TestResolve_Promote_Semver_E002_BuildMetadataDestination(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.3\n", "", nil)
	mr.QueueResponse("", "", nil)
	mr.QueueResponse("prod/1.2.4+7\n", "", nil)

	_, err := perenv.New(mr, semverPerEnvCfg(), "prod", false, semverCalc("0.1.0")).Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrDestinationAhead), "got %v", err)
}

// The destination's latest tag is chosen by §11, not by git's first line.
func TestResolve_Promote_Semver_E002_MisorderedDestination(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.4\n", "", nil)
	mr.QueueResponse("", "", nil)
	mr.QueueResponse("prod/1.2.3\nprod/1.2.10\n", "", nil)

	_, err := perenv.New(mr, semverPerEnvCfg(), "prod", false, semverCalc("0.1.0")).Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrDestinationAhead), "got %v", err)
}

// E002 must still compare against the highest tag of any kind (a pre-release ahead of the
// candidate is still a regression), but the reported Result.CurrentTag — which feeds the promote
// hook's previous_tag — must be the highest RELEASE tag, never a pre-release.
func TestResolve_Promote_Semver_E002_SeesPreRelease(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.5\n", "", nil)
	mr.QueueResponse("", "", nil)
	mr.QueueResponse("prod/1.3.0-rc.1\nprod/1.2.0\n", "", nil)

	_, err := perenv.New(mr, semverPerEnvCfg(), "prod", false, semverCalc("0.1.0")).Resolve()
	require.Error(t, err)
	assert.True(t, errors.Is(err, perenv.ErrDestinationAhead), "E002 must still see the pre-release: got %v", err)
}

func TestResolve_Promote_Semver_CurrentTag_ReleaseOnly_ForceBypassesPreRelease(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.5\n", "", nil)
	mr.QueueResponse("", "", nil)
	mr.QueueResponse("prod/1.3.0-rc.1\nprod/1.2.0\n", "", nil)

	result, err := perenv.New(mr, semverPerEnvCfg(), "prod", true, semverCalc("0.1.0")).Resolve()
	require.NoError(t, err)
	assert.Equal(t, "prod/1.2.0", result.CurrentTag, "CurrentTag must be the highest release tag, not the pre-release")
}

func TestResolve_Promote_Semver_CurrentTag_ReleaseAlreadyHighest(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/1.2.5\n", "", nil)
	mr.QueueResponse("", "", nil)
	mr.QueueResponse("prod/1.2.0\nprod/1.1.0-rc.1\n", "", nil)

	result, err := perenv.New(mr, semverPerEnvCfg(), "prod", false, semverCalc("0.1.0")).Resolve()
	require.NoError(t, err)
	assert.Equal(t, "prod/1.2.0", result.CurrentTag)
}

// calver-per-env shares this package; its zero-padded versions are not valid SemVer and must keep
// resolving exactly as before.
func TestResolve_Auto_Calver_ZeroPaddedUnaffected(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/2026.05.3\ndev/2026.05.2\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: a\n\x00", "", nil) // git log <current>..HEAD: one new commit

	cfg := &config.Config{
		Versioning:   config.Versioning{Strategy: "calver-per-env", Format: "YYYY.MM.PATCH"},
		Environments: map[string]config.Environment{"dev": {Bump: "auto", TagFormat: "dev/{version}"}},
	}
	result, err := perenv.New(mr, cfg, "dev", false, calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24))).Resolve()
	require.NoError(t, err)
	assert.Equal(t, "dev/2026.05.4", result.Tag)
	assert.Equal(t, "dev/2026.05.3", result.CurrentTag)
}

// TestResolve_Promote_CurrentTagIsAlwaysAParsedTag covers T383: Result.CurrentTag reaches the hook
// variable previous_tag, so a destination tag that does not parse as a version (any pushed ref name
// is allowed, shell syntax included) must never be reported, however git sorts it.
func TestResolve_Promote_CurrentTagIsAlwaysAParsedTag(t *testing.T) {
	const hostile = "prod/$(touch pwned)"
	tests := []struct {
		name     string
		strategy string
		calc     perenv.VersionCalculator
		srcTag   string
		destTags string
		want     string
	}{
		{"semver, hostile tag sorts first", "semver-per-env", semverCalc("0.1.0"), "dev/1.2.3", hostile + "\nprod/1.0.0\n", "prod/1.0.0"},
		{"semver, only a hostile tag", "semver-per-env", semverCalc("0.1.0"), "dev/1.2.3", hostile + "\n", ""},
		{"calver, hostile tag sorts first", "calver-per-env", calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)), "dev/2026.05.3", hostile + "\nprod/2026.05.1\n", "prod/2026.05.1"},
		{"calver, only a hostile tag", "calver-per-env", calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)), "dev/2026.05.3", hostile + "\n", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(tc.srcTag+"\n", "", nil) // git tag -l dev/*
			mr.QueueResponse("", "", nil)             // candidate does not exist
			mr.QueueResponse(tc.destTags, "", nil)    // git tag -l prod/*

			cfg := &config.Config{
				Versioning: config.Versioning{Strategy: tc.strategy, Format: "YYYY.MM.PATCH"},
				Environments: map[string]config.Environment{
					"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
					"prod": {Bump: "promote", TagFormat: "prod/{version}"},
				},
			}

			result, err := perenv.New(mr, cfg, "prod", false, tc.calc).Resolve()
			require.NoError(t, err)
			assert.Equal(t, tc.want, result.CurrentTag)
		})
	}
}

// calver-per-env must report, and promote from, the highest tag by calendar value, whatever order
// git lists them in: the next version is already derived from the highest (T384), so a CurrentTag
// taken from git's first line could name a different tag.
func TestResolve_CalverPerEnv_UsesTheHighestTagWhateverGitsOrder(t *testing.T) {
	calc := calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24))
	cfg := &config.Config{
		Versioning: config.Versioning{Strategy: "calver-per-env", Format: "YYYY.MM.PATCH"},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", TagFormat: "prod/{version}"},
		},
	}
	misleading := "dev/2026.05.1\ndev/2026.05.3\ndev/2026.04.9\n"

	t.Run("auto reports the tag the next version came from", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse(misleading, "", nil)
		mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: a\n\x00", "", nil) // git log <current>..HEAD: one new commit

		result, err := perenv.New(mr, cfg, "dev", false, calc).Resolve()
		require.NoError(t, err)
		assert.Equal(t, "dev/2026.05.3", result.CurrentTag)
		assert.Equal(t, "dev/2026.05.4", result.Tag)
	})

	t.Run("promote picks the highest source tag", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse(misleading, "", nil) // git tag -l dev/*
		mr.QueueResponse("", "", nil)         // candidate does not exist
		mr.QueueResponse("prod/2026.05.1\nprod/2026.05.2\n", "", nil)

		result, err := perenv.New(mr, cfg, "prod", false, calc).Resolve()
		require.NoError(t, err)
		assert.Equal(t, "prod/2026.05.3", result.Tag)
		assert.Equal(t, "prod/2026.05.2", result.CurrentTag, "the highest destination tag, not git's first line")
	})

	t.Run("promote refuses when the destination is ahead by calendar value", func(t *testing.T) {
		mr := exectest.NewMockRunner()
		mr.QueueResponse("dev/2026.05.1\n", "", nil)
		mr.QueueResponse("", "", nil)
		mr.QueueResponse("prod/2026.04.1\nprod/2026.05.2\n", "", nil) // the ahead tag is not first

		_, err := perenv.New(mr, cfg, "prod", false, calc).Resolve()
		require.ErrorIs(t, err, perenv.ErrDestinationAhead)
	})
}

// Every CalVer format reads its existing tags, not only three-number ones: the next release in the
// same period increments PATCH.
func TestResolve_Auto_Calver_EveryFormatReadsItsTags(t *testing.T) {
	now := fixedNow(2026, time.May, 7)
	tests := []struct {
		format, existing, want string
	}{
		{"YYYY.MM.PATCH", "2026.05.0", "2026.05.1"},
		{"YYYY.MM.DD.PATCH", "2026.05.07.0", "2026.05.07.1"},
		{"YYYY.WW.PATCH", "2026.19.0", "2026.19.1"},
		{"YYYY.QQ.PATCH", "2026.2.0", "2026.2.1"},
		{"YYYY.SS.PATCH", "2026.1.0", "2026.1.1"},
		{"YYYY.PATCH", "2026.0", "2026.1"},
		{"YYYY.MM.PATCH-lts", "2026.05.0-lts", "2026.05.1-lts"},
	}
	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("dev/"+tc.existing+"\n", "", nil)
			mr.QueueResponse("0000000000000000000000000000000000000001\x01fix: a\n\x00", "", nil) // git log <current>..HEAD: one new commit
			cfg := &config.Config{
				Versioning:   config.Versioning{Strategy: "calver-per-env", Format: tc.format},
				Environments: map[string]config.Environment{"dev": {Bump: "auto", TagFormat: "dev/{version}"}},
			}

			result, err := perenv.New(mr, cfg, "dev", false, calverCalc(tc.format, now)).Resolve()

			require.NoError(t, err)
			assert.Equal(t, "dev/"+tc.want, result.Tag)
			assert.Equal(t, "dev/"+tc.existing, result.CurrentTag)
		})
	}
}

// E002 compares CalVer versions through the format, so a format with more components or a trailing
// literal still sees a destination that is ahead.
func TestResolve_Promote_Calver_E002_EveryFormat(t *testing.T) {
	tests := []struct {
		format, candidate, ahead string
	}{
		{"YYYY.MM.DD.PATCH", "2026.05.07.0", "2026.05.07.1"},
		{"YYYY.PATCH", "2026.0", "2026.1"},
		{"YYYY.MM.PATCH-lts", "2026.05.0-lts", "2026.05.1-lts"},
	}
	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse("dev/"+tc.candidate+"\n", "", nil) // git tag -l dev/*
			mr.QueueResponse("", "", nil)                       // git tag -l prod/<candidate>
			mr.QueueResponse("prod/"+tc.ahead+"\n", "", nil)    // git tag -l prod/*
			cfg := &config.Config{
				Versioning: config.Versioning{Strategy: "calver-per-env", Format: tc.format},
				Environments: map[string]config.Environment{
					"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
					"prod": {Bump: "promote", TagFormat: "prod/{version}"},
				},
			}

			_, err := perenv.New(mr, cfg, "prod", false, calverCalc(tc.format, fixedNow(2026, time.May, 7))).Resolve()

			assert.ErrorIs(t, err, perenv.ErrDestinationAhead)
		})
	}
}

// calver-per-env needs a commit since the environment's current tag too.
func TestResolve_Auto_Calver_NoCommitSinceTheCurrentTag(t *testing.T) {
	cfg := &config.Config{
		Versioning:   config.Versioning{Strategy: "calver-per-env", Format: "YYYY.MM.PATCH"},
		Environments: map[string]config.Environment{"dev": {Bump: "auto", TagFormat: "dev/{version}"}},
	}
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/2026.05.0\n", "", nil) // git tag -l dev/*
	mr.QueueResponse("", "", nil)                // git log dev/2026.05.0..HEAD → nothing

	_, err := perenv.New(mr, cfg, "dev", false, calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24))).Resolve()

	require.ErrorIs(t, err, versioning.ErrNothingToRelease)
	assert.Contains(t, err.Error(), "no commits since dev/2026.05.0")
}
