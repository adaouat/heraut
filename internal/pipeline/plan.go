package pipeline

import (
	"context"
	"fmt"
	"slices"
)

// PlanStep is one action a real release would take. Action is one of hook, changelog,
// commit_changelog, tag, push_tag, notes or publish; the other fields apply per action.
type PlanStep struct {
	Action     string   `json:"action"`
	Point      string   `json:"point,omitempty"`    // hook: post_bump, pre_changelog, pre_tag, post_tag, pre_release, post_release
	Target     string   `json:"target,omitempty"`   // changelog file, tag, or platform name
	Commands   []string `json:"commands,omitempty"` // hook: the rendered commands
	Stage      []string `json:"stage,omitempty"`    // hook: the rendered stage patterns
	Notes      bool     `json:"notes,omitempty"`    // publish: release notes are generated for it
	Assets     bool     `json:"assets,omitempty"`   // publish: assets are uploaded
	PreRelease bool     `json:"pre_release,omitempty"`
	// PushOptions are commit_changelog's and push_tag's --push-option values (ADR-0079).
	PushOptions []string `json:"push_options,omitempty"`
	// Refs are the refspecs push_tag sends: the branch refspec when a changelog commit goes with the
	// tag, then refs/tags/<tag>. Atomic is true when they go in one `git push --atomic` (ADR-0083).
	Refs   []string `json:"refs,omitempty"`
	Atomic bool     `json:"atomic,omitempty"`
}

// Plan is what Run would do, computed without executing, writing or contacting anything.
type Plan struct {
	Tag        string
	Version    string
	CurrentTag string
	PreRelease bool
	Warnings   []string
	Steps      []PlanStep
}

// Plan resolves the version and lists the actions Run would take, in order, from the same step
// list Run executes. Hooks are rendered, never executed.
func (p *Pipeline) Plan() (Plan, error) {
	result, err := p.resolver.Resolve()
	if err != nil {
		return Plan{}, fmt.Errorf("resolving version: %w", err)
	}
	if err := result.MajorConfirmationError(); err != nil {
		return Plan{}, err
	}
	flow := p.releaseFlow(context.Background(), result) // Plan runs no step, so no request uses it
	plan := Plan{Tag: result.Tag, Version: result.Version, CurrentTag: result.CurrentTag, PreRelease: flow.prerelease, Warnings: append(slices.Clone(result.Warnings), p.cfg.Warnings...)}
	// The gates run as in a dry run, so --json refuses what the plain dry run refuses; their
	// warnings go into the plan instead of the (discarded) output.
	p.collected = &plan.Warnings
	defer func() { p.collected = nil }()
	for _, s := range flow.steps() {
		if s.gate != nil {
			if err := s.gate(); err != nil {
				return Plan{}, err
			}
			continue
		}
		if s.plan == nil {
			continue
		}
		entries, err := s.plan()
		if err != nil {
			return Plan{}, err
		}
		plan.Steps = append(plan.Steps, entries...)
	}
	return plan, nil
}
