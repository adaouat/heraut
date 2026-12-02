package semver_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/adaouat/heraut/internal/versioning"
	"github.com/adaouat/heraut/internal/versioning/semver"
)

// Property tests: they need no reference implementation. `go test` runs only the seeds below;
// `go test -fuzz=<name> ./internal/versioning/semver` explores further.

// semver.org's valid and invalid examples, plus heraut's own edge cases.
var fuzzSeeds = []string{
	"0.0.4", "1.2.3", "10.20.30", "1.1.2-prerelease+meta", "1.1.2+meta", "1.1.2+meta-valid",
	"1.0.0-alpha", "1.0.0-alpha.beta.1", "1.0.0-alpha0.valid", "1.0.0-alpha.0valid",
	"1.0.0-alpha-a.b-c-somethinglong+build.1-aef.1-its-okay", "1.0.0-rc.1+build.1",
	"10.2.3-DEV-SNAPSHOT", "1.2.3----RC-SNAPSHOT.12.9.1--.12+788", "1.0.0+0.build.1-rc.10000aaa-kk-0.1",
	"1.0.0-0A.is.legal", "1.4.0+007", "1.9.0", "1.10.0", "2.0.0-rc.11",
	"1", "1.2", "1.2.3-0123", "1.1.2+.123", "+invalid", "-invalid", "alpha", "1.0.0-alpha_beta",
	"1.0.0-alpha..1", "01.1.1", "1.01.1", "1.1.01", "1.2.3.DEV", "9.8.7+meta+meta", "v1.2.3", "1.2.3.4",
	"99999999999999999999999.0.0",
}

func sign(n int) int { return max(-1, min(1, n)) }

// A version heraut accepts prints back as the same text, parses back to itself, and equals itself.
func FuzzParse(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, err := semver.Parse(s)
		if err != nil {
			return
		}
		if got := v.String(); got != s {
			t.Fatalf("Parse(%q).String() = %q", s, got)
		}
		again, err := semver.Parse(v.String())
		if err != nil {
			t.Fatalf("Parse(%q) accepted, but its String() %q does not parse: %v", s, v.String(), err)
		}
		if semver.Compare(v, again) != 0 {
			t.Fatalf("%q does not compare equal to itself after a round trip", s)
		}
		if v.IsPreRelease() != (len(v.Pre) > 0) {
			t.Fatalf("%q: IsPreRelease() = %v with Pre %q", s, v.IsPreRelease(), v.Pre)
		}
	})
}

// Compare is a total order that ignores build metadata (SemVer §11): antisymmetric, transitive,
// and equal exactly when the core and the pre-release identifiers match.
func FuzzCompare(f *testing.F) {
	for i := range fuzzSeeds {
		f.Add(fuzzSeeds[i], fuzzSeeds[(i+1)%len(fuzzSeeds)], fuzzSeeds[(i+7)%len(fuzzSeeds)])
	}
	f.Fuzz(func(t *testing.T, sa, sb, sc string) {
		a, errA := semver.Parse(sa)
		b, errB := semver.Parse(sb)
		c, errC := semver.Parse(sc)
		if errA != nil || errB != nil || errC != nil {
			return
		}
		ab, rev := semver.Compare(a, b), semver.Compare(b, a)
		if sign(ab) != -sign(rev) {
			t.Fatalf("Compare(%q, %q) = %d but Compare(%q, %q) = %d", sa, sb, ab, sb, sa, rev)
		}
		same := a.Core() == b.Core() && slices.Equal(a.Pre, b.Pre)
		if (ab == 0) != same {
			t.Fatalf("Compare(%q, %q) = %d, but core and pre-release equal = %v", sa, sb, ab, same)
		}
		if ab <= 0 && semver.Compare(b, c) <= 0 && semver.Compare(a, c) > 0 {
			t.Fatalf("not transitive: %q <= %q <= %q but %q > %q", sa, sb, sc, sa, sc)
		}
		if a.IsPreRelease() && !b.IsPreRelease() && a.Core() == b.Core() && ab >= 0 {
			t.Fatalf("pre-release %q must sort below its release %q", sa, sb)
		}
	})
}

// Bumping a release gives a release that sorts above it (or the same version for BumpNone), with
// the lower parts reset to zero.
func FuzzBumpVersion(f *testing.F) {
	for _, s := range fuzzSeeds {
		for level := range uint8(4) {
			f.Add(s, level)
		}
	}
	f.Fuzz(func(t *testing.T, s string, level uint8) {
		v, err := semver.Parse(s)
		if err != nil || v.IsPreRelease() || len(v.Build) > 0 {
			return
		}
		bump := versioning.BumpType(level % 4)
		out, err := semver.BumpVersion(s, bump)
		if err != nil {
			atTop := (bump == versioning.BumpMajor && v.Major == math.MaxUint64) ||
				(bump == versioning.BumpMinor && v.Minor == math.MaxUint64) ||
				(bump == versioning.BumpPatch && v.Patch == math.MaxUint64)
			if atTop && errors.Is(err, semver.ErrInvalidVersion) {
				return // the bumped part is already the largest number Parse reads
			}
			t.Fatalf("BumpVersion(%q, %d): %v", s, bump, err)
		}
		next, err := semver.Parse(out)
		if err != nil {
			t.Fatalf("BumpVersion(%q, %d) = %q, which does not parse: %v", s, bump, out, err)
		}
		if next.IsPreRelease() || len(next.Build) > 0 {
			t.Fatalf("BumpVersion(%q, %d) = %q, not a plain release", s, bump, out)
		}
		c := semver.Compare(next, v)
		switch bump {
		case versioning.BumpNone:
			if c != 0 {
				t.Fatalf("BumpVersion(%q, none) = %q, want it unchanged", s, out)
			}
		case versioning.BumpMajor:
			if c <= 0 || next.Major != v.Major+1 || next.Minor != 0 || next.Patch != 0 {
				t.Fatalf("BumpVersion(%q, major) = %q", s, out)
			}
		case versioning.BumpMinor:
			if c <= 0 || next.Major != v.Major || next.Minor != v.Minor+1 || next.Patch != 0 {
				t.Fatalf("BumpVersion(%q, minor) = %q", s, out)
			}
		default:
			if c <= 0 || next.Major != v.Major || next.Minor != v.Minor || next.Patch != v.Patch+1 {
				t.Fatalf("BumpVersion(%q, patch) = %q", s, out)
			}
		}
	})
}
