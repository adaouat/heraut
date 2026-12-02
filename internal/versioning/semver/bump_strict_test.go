package semver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/adaouat/heraut/internal/versioning"
	"github.com/adaouat/heraut/internal/versioning/semver"
)

func TestBumpVersion_RejectsParts_NotPlainNumbers(t *testing.T) {
	tests := []struct {
		name    string
		current string
	}{
		{"leading zero in major", "01.2.3"},
		{"leading zero in minor", "1.02.3"},
		{"leading zero in patch", "1.2.03"},
		{"plus sign", "+1.2.3"},
		{"minus sign", "1.-2.3"},
		{"extra part", "1.2.3.4"},
		{"pre-release suffix", "1.2.3-rc.1"},
		{"empty part", "1..3"},
		{"overflow", "1.2.99999999999999999999"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := semver.BumpVersion(tc.current, versioning.BumpPatch)
			require.Error(t, err)
			assert.ErrorIs(t, err, semver.ErrInvalidVersion)
		})
	}
}

func TestBumpVersion_AcceptsZeroParts(t *testing.T) {
	got, err := semver.BumpVersion("0.0.0", versioning.BumpPatch)
	require.NoError(t, err)
	assert.Equal(t, "0.0.1", got)
}

// BumpVersion counts as far as Parse reads (uint64) and refuses to bump a part already at the top,
// rather than wrapping it to a negative number.
func TestBumpVersion_LargestNumbers(t *testing.T) {
	const maxInt, maxUint = "9223372036854775807", "18446744073709551615"
	tests := []struct {
		name    string
		current string
		bump    versioning.BumpType
		want    string
	}{
		{"major past int", maxInt + ".0.0", versioning.BumpMajor, "9223372036854775808.0.0"},
		{"minor past int", "1." + maxInt + ".0", versioning.BumpMinor, "1.9223372036854775808.0"},
		{"patch past int", "1.2." + maxInt, versioning.BumpPatch, "1.2.9223372036854775808"},
		{"major resets a top minor", "1." + maxUint + "." + maxUint, versioning.BumpMajor, "2.0.0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := semver.BumpVersion(tc.current, tc.bump)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	for _, tc := range []struct {
		current string
		bump    versioning.BumpType
	}{
		{maxUint + ".0.0", versioning.BumpMajor},
		{"1." + maxUint + ".0", versioning.BumpMinor},
		{"1.2." + maxUint, versioning.BumpPatch},
	} {
		_, err := semver.BumpVersion(tc.current, tc.bump)
		require.Error(t, err, tc.current)
		assert.ErrorIs(t, err, semver.ErrInvalidVersion, tc.current)
	}
}
