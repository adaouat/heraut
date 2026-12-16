package perenv

import (
	"fmt"

	"github.com/adaouat/heraut/internal/config"
	"github.com/adaouat/heraut/internal/port"
	"github.com/adaouat/heraut/internal/versioning"
	"github.com/adaouat/heraut/internal/versioning/tagfmt"
)

func resolveAuto(runner port.Runner, cfg *config.Config, env string, calc VersionCalculator) (versioning.Result, error) {
	tf := tagFormat(cfg, env)

	glob, err := tagfmt.GlobPattern(tf, tagfmt.Tokens{Env: env})
	if err != nil {
		return versioning.Result{}, fmt.Errorf("building tag glob for %q: %w", env, err)
	}

	stdout, _, err := runner.Run("git", "tag", "-l", glob, "--sort=-version:refname")
	if err != nil {
		return versioning.Result{}, fmt.Errorf("listing tags for env %q: %w", env, err)
	}

	tags, bareVersions := releaseTags(cfg.Versioning.Strategy, tf, cfg.Versioning.Format, splitLines(stdout))
	var currentTag string
	if len(tags) > 0 {
		currentTag = tags[0]
	}

	var nextVersion string
	if cfg.Versioning.Strategy == "calver-per-env" {
		// Like SemVer, a release needs a commit since the environment's current tag.
		if currentTag != "" {
			since, err := versioning.CommitsSince(runner, currentTag)
			if err != nil {
				return versioning.Result{}, err
			}
			if since.Total == 0 {
				return versioning.Result{}, versioning.NothingToReleasef("no commits since %s — create at least one commit before running heraut release", currentTag)
			}
			if err := since.AllRevertedError(currentTag); err != nil {
				return versioning.Result{}, err
			}
		}
		nextVersion, err = calc.BumpFromDate(bareVersions)
		if err != nil {
			return versioning.Result{}, fmt.Errorf("computing next version: %w", err)
		}
	} else {
		// semver-per-env: fetch commits since the latest tag (skip if no tags yet).
		var commits []string
		if currentTag != "" {
			since, err := versioning.CommitsSince(runner, currentTag)
			if err != nil {
				return versioning.Result{}, err
			}
			if err := since.AllRevertedError(currentTag); err != nil {
				return versioning.Result{}, err
			}
			commits = since.Messages
		}
		nextVersion, err = calc.BumpAuto(bareVersions, commits)
		if err != nil {
			return versioning.Result{}, fmt.Errorf("computing next version: %w", err)
		}
	}

	newTag, err := tagfmt.Render(tf, tagfmt.Tokens{Env: env, Version: nextVersion})
	if err != nil {
		return versioning.Result{}, fmt.Errorf("rendering tag: %w", err)
	}

	return versioning.Result{
		Version:    nextVersion,
		Tag:        newTag,
		CurrentTag: currentTag,
	}, nil
}

func splitLines(s string) []string {
	return port.TagNames(s)
}
