package app_test

import (
	"strings"
	"testing"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/adaouat/heraut/internal/app"
	"github.com/adaouat/heraut/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stayAtV0SemverCfg() *config.Config {
	return &config.Config{
		Version: "1",
		Versioning: config.Versioning{
			Strategy: "semver",
			Bump:     &config.BumpConfig{StayAtV0: true},
		},
	}
}

func stayAtV0PerEnvCfg() *config.Config {
	return &config.Config{
		Version: "1",
		Versioning: config.Versioning{
			Strategy: "semver-per-env",
			Bump:     &config.BumpConfig{StayAtV0: true},
		},
		Environments: map[string]config.Environment{
			"dev":  {Bump: "auto", TagFormat: "dev/{version}"},
			"prod": {Bump: "promote", Source: "dev", TagFormat: "prod/{version}"},
		},
	}
}

func TestNewResolver_Semver_StayAtV0_HoldsBackAndWarns(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("v0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)

	r, err := app.NewResolver(stayAtV0SemverCfg(), "", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "v0.69.0", res.Tag)
	require.Len(t, res.Warnings, 1)
	assert.Contains(t, res.Warnings[0], "v1.0.0 → v0.69.0")
	assert.Contains(t, res.Warnings[0], "feat!: break the api")
}

func TestNewResolver_Semver_StayAtV0_EmptyTagPrefix_ShowsBareVersionUnchanged(t *testing.T) {
	cfg := stayAtV0SemverCfg()
	cfg.Versioning.TagPrefix = strPtr("")
	mr := exectest.NewMockRunner()
	mr.QueueResponse("0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)

	r, err := app.NewResolver(cfg, "", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "0.69.0", res.Tag)
	require.Len(t, res.Warnings, 1)
	assert.Contains(t, res.Warnings[0], "1.0.0 → 0.69.0", "no tag_prefix means the rewrite is a no-op")
}

func TestNewResolver_Semver_StayAtV0_CommitSubjectContainingHeldVersion_LeftUnchanged(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("v0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: bump vendored lib to 0.69.0\x00", "", nil)

	r, err := app.NewResolver(stayAtV0SemverCfg(), "", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	require.Len(t, res.Warnings, 1)
	lines := strings.Split(res.Warnings[0], "\n")
	require.Len(t, lines, 2)
	assert.Contains(t, lines[0], "v1.0.0 → v0.69.0", "the headline shows the real tag")
	assert.Equal(t, "  - feat!: bump vendored lib to 0.69.0", lines[1],
		"a commit subject that happens to contain the bare held version must not be mangled by the headline-only rewrite")
}

func TestNewResolver_Semver_WithAllowMajor_ReleasesMajorWithoutWarning(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("v0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)

	r, err := app.NewResolver(stayAtV0SemverCfg(), "", false, "", "", mr, app.WithAllowMajor(true))
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "v1.0.0", res.Tag)
	assert.Empty(t, res.Warnings)
}

func TestNewResolver_Semver_WithoutStayAtV0_NoWarning(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("v0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)

	r, err := app.NewResolver(semverCfg(), "", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "v1.0.0", res.Tag)
	assert.Empty(t, res.Warnings)
}

func TestNewResolver_SetVersion_AllowMajorIsNoOp(t *testing.T) {
	r, err := app.NewResolver(stayAtV0SemverCfg(), "", false, "v1.0.0", "", exectest.NewMockRunner(), app.WithAllowMajor(true), app.WithoutCollisionGuard())
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "v1.0.0", res.Tag)
	assert.Empty(t, res.Warnings)
}

func TestNewResolver_SemverPerEnv_AutoEnvHoldsBackAndWarns(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)

	r, err := app.NewResolver(stayAtV0PerEnvCfg(), "dev", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "dev/0.69.0", res.Tag)
	require.Len(t, res.Warnings, 1)
	assert.Contains(t, res.Warnings[0], "dev/1.0.0 → dev/0.69.0")
}

func TestNewResolver_SemverPerEnv_AllowMajor(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/0.68.0\n", "", nil)
	mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)

	r, err := app.NewResolver(stayAtV0PerEnvCfg(), "dev", false, "", "", mr, app.WithAllowMajor(true))
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "dev/1.0.0", res.Tag)
	assert.Empty(t, res.Warnings)
}

func TestNewResolver_SemverPerEnv_PromoteEnvHasNoWarnings(t *testing.T) {
	mr := exectest.NewMockRunner()
	mr.QueueResponse("dev/0.68.0\n", "", nil) // git tag -l dev/*        → source env tags
	mr.QueueResponse("", "", nil)             // git tag -l prod/0.68.0  → candidate does not exist yet
	mr.QueueResponse("", "", nil)             // git tag -l prod/*       → no prod tags yet

	r, err := app.NewResolver(stayAtV0PerEnvCfg(), "prod", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.Equal(t, "prod/0.68.0", res.Tag)
	assert.Empty(t, res.Warnings)
}

func TestNewResolver_Calver_StayAtV0_IsInertAndWarningFree(t *testing.T) {
	cfg := calverCfg()
	cfg.Versioning.Bump = &config.BumpConfig{StayAtV0: true}
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git tag -l *  → no tags yet
	mr.QueueResponse("", "", nil) // git tag -l    → no tag under another prefix either

	r, err := app.NewResolver(cfg, "", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.NotEmpty(t, res.Tag)
	assert.Empty(t, res.Warnings)
	require.Len(t, mr.Calls, 2, "calver reads tags only; it never inspects commits for a bump")
	assert.Equal(t, []string{"tag", "-l"}, mr.Calls[1].Args, "a first release looks for tags under another prefix")
}

func TestNewResolver_CalverPerEnv_StayAtV0_IsInertAndWarningFree(t *testing.T) {
	cfg := &config.Config{
		Version: "1",
		Versioning: config.Versioning{
			Strategy: "calver-per-env",
			Format:   "YYYY.MM.PATCH",
			Bump:     &config.BumpConfig{StayAtV0: true},
		},
		Environments: map[string]config.Environment{
			"dev": {Bump: "auto", TagFormat: "dev/{version}"},
		},
	}
	mr := exectest.NewMockRunner()
	mr.QueueResponse("", "", nil) // git tag -l dev/*  → no tags yet

	r, err := app.NewResolver(cfg, "dev", false, "", "", mr)
	require.NoError(t, err)
	res, err := r.Resolve()
	require.NoError(t, err)

	assert.NotEmpty(t, res.Tag)
	assert.Empty(t, res.Warnings)
	require.Len(t, mr.Calls, 1, "calver-per-env reads tags only; it never inspects commits for a bump")
}

func TestNewResolver_Semver_PreRelease_StayAtV0_NamesPreReleaseCandidates(t *testing.T) {
	relPrefix := "rel-"
	tests := []struct {
		name   string
		prefix *string
		pfx    string
	}{
		{"default prefix", nil, "v"},
		{"custom prefix", &relPrefix, "rel-"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := stayAtV0SemverCfg()
			cfg.Versioning.TagPrefix = tc.prefix
			mr := exectest.NewMockRunner()
			mr.QueueResponse(tc.pfx+"0.3.0\n", "", nil)
			mr.QueueResponse("0000000000000000000000000000000000000001\x01feat!: break the api\x00", "", nil)
			mr.QueueResponse(tc.pfx+"0.3.0\n", "", nil)

			r, err := app.NewResolver(cfg, "", false, "", "", mr, app.WithPreRelease("rc"))
			require.NoError(t, err)
			res, err := r.Resolve()
			require.NoError(t, err)

			assert.Equal(t, tc.pfx+"0.4.0-rc.1", res.Tag)
			require.Len(t, res.Warnings, 1)
			want := "major bump held back by versioning.bump.stay_at_v0: " + tc.pfx + "1.0.0-rc.1 → " + tc.pfx + "0.4.0-rc.1" +
				" (pass --allow-major on this run to get " + tc.pfx + "1.0.0-rc.1 instead)\n  - feat!: break the api"
			assert.Equal(t, want, res.Warnings[0])
		})
	}
}
