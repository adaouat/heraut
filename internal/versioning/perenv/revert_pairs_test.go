package perenv_test

import (
	"strings"
	"testing"
	"time"

	"github.com/adaouat/forge/exec/exectest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/adaouat/heraut/internal/config"
	"github.com/adaouat/heraut/internal/testutil"
	"github.com/adaouat/heraut/internal/versioning"
	"github.com/adaouat/heraut/internal/versioning/perenv"
)

func TestResolve_Auto_AllRevertedSinceTheCurrentTag(t *testing.T) {
	reverted := testutil.RevertedPair("feat: x", strings.Repeat("a", 40), strings.Repeat("b", 40))
	tests := []struct {
		name string
		cfg  *config.Config
		calc perenv.VersionCalculator
		tags string
	}{
		{
			name: "semver-per-env",
			cfg: &config.Config{
				Versioning:   config.Versioning{Strategy: "semver-per-env"},
				Environments: map[string]config.Environment{"dev": {Bump: "auto", TagFormat: "dev/{version}"}},
			},
			calc: semverCalc("0.1.0"),
			tags: "dev/1.2.3\n",
		},
		{
			name: "calver-per-env",
			cfg: &config.Config{
				Versioning:   config.Versioning{Strategy: "calver-per-env", Format: "YYYY.MM.PATCH"},
				Environments: map[string]config.Environment{"dev": {Bump: "auto", TagFormat: "dev/{version}"}},
			},
			calc: calverCalc("YYYY.MM.PATCH", fixedNow(2026, time.May, 24)),
			tags: "dev/2026.05.0\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mr := exectest.NewMockRunner()
			mr.QueueResponse(tc.tags, "", nil)
			mr.QueueResponse(reverted, "", nil)

			_, err := perenv.New(mr, tc.cfg, "dev", false, tc.calc).Resolve()

			require.ErrorIs(t, err, versioning.ErrNothingToRelease)
			assert.Contains(t, err.Error(), "every commit since then is reverted in the same release")
			assert.Contains(t, err.Error(), "feat: x (aaaaaaa), reverted by bbbbbbb")
		})
	}
}
