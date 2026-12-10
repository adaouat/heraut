package pipeline

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/adaouat/heraut/internal/port"
)

const defaultCommitMessage = "chore(release): ${version}"

type gitHelper struct {
	runner port.Runner
	// branchPending records that the last commitChangelog left the branch with something for origin,
	// which pushRelease sends.
	branchPending bool
	// pushed records whether pushRelease pushed the branch, so a summary never claims a push that
	// didn't happen.
	pushed bool
	// currentBranch caches the checked-out branch's name for failure messages.
	currentBranch string
	// interactiveRunner runs commands that may need a real terminal — a GPG pinentry prompt during
	// `git commit`/`git tag -s`, T260 — connecting stdin/stdout/stderr directly instead of
	// capturing them (forge v0.19.0's CmdRunner.Interactive). Falls back to runner when nil, so
	// every construction that doesn't set it (every pre-T260 test, any caller that hasn't opted
	// in) behaves exactly as before.
	interactiveRunner port.Runner
	// pushBranch names the branch the changelog commit goes to from a detached HEAD; empty pushes
	// HEAD to the checked-out branch.
	pushBranch string
}

func (g *gitHelper) run(name string, args ...string) error {
	_, _, err := g.runner.Run(name, args...)
	return err
}

// interactiveOrRunner returns interactiveRunner, falling back to the regular runner when none is
// configured. Shared by runInteractive and hook execution (T268) so both reach the same
// real-terminal runner instance rather than each tracking their own fallback.
func (g *gitHelper) interactiveOrRunner() port.Runner {
	if g.interactiveRunner != nil {
		return g.interactiveRunner
	}
	return g.runner
}

// runInteractive runs name with args using interactiveRunner, falling back to the regular runner
// when none is configured.
func (g *gitHelper) runInteractive(name string, args ...string) error {
	_, _, err := g.interactiveOrRunner().Run(name, args...)
	return err
}

// commitChangelog stages files (the changelog path plus any hook-declared stage patterns,
// ADR-0061) and commits them with msg. It never pushes: pushRelease sends the commit later, with
// the tag (ADR-0083). Reports whether a commit was actually created: when `git add` stages nothing
// across every path — every file byte-identical to the last commit — it returns (false, nil)
// without committing so the caller can warn and continue to tag/publish rather than failing on
// git's "nothing to commit" exit. When push is set, branchPending records whether the branch has
// something to push: this run's commit, or a HEAD already ahead of its upstream — a previous run
// may have committed locally and failed at the push, and the tag pushed afterwards would otherwise
// point at a commit on no remote branch (T360). A files entry that matches nothing on disk is a
// `git add` failure like any other, propagated as-is (ADR-0061 Design §4).
func (g *gitHelper) commitChangelog(files []string, msg string, push bool) (bool, error) {
	if err := g.run("git", append([]string{"add"}, files...)...); err != nil {
		return false, fmt.Errorf("git add: %w", err)
	}
	staged, err := g.hasStagedChanges()
	if err != nil {
		return false, err
	}
	if staged {
		if err := g.runInteractive("git", "commit", "-m", msg); err != nil {
			return false, fmt.Errorf("git commit: %w", err)
		}
	}
	g.branchPending = push && (staged || g.aheadOfUpstream())
	return staged, nil
}

// commitPushRef is the refspec the changelog commit is pushed with. A detached HEAD has no branch
// for `git push origin HEAD` to update, so it names the CI job's branch.
func (g *gitHelper) commitPushRef() string {
	if g.pushBranch == "" {
		return "HEAD"
	}
	return "HEAD:refs/heads/" + g.pushBranch
}

// aheadOfUpstream reports whether HEAD holds commits its upstream lacks. It answers false when it
// cannot tell — a detached HEAD (the norm in CI checkouts) or a branch without an upstream — where
// pushing HEAD would fail and the run has nothing of its own to deliver.
func (g *gitHelper) aheadOfUpstream() bool {
	out, _, err := g.runner.Run("git", "rev-list", "--count", "@{u}..HEAD")
	if err != nil {
		return false
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	return err == nil && n > 0
}

// hasStagedChanges reports whether the index holds any staged change. A genuine git
// failure is returned as an error rather than misread as "nothing staged".
func (g *gitHelper) hasStagedChanges() (bool, error) {
	out, _, err := g.runner.Run("git", "diff", "--cached", "--name-only")
	if err != nil {
		return false, fmt.Errorf("git diff --cached: %w", err)
	}
	return strings.TrimSpace(out) != "", nil
}

func (g *gitHelper) tag(tag, msg string, annotated, sign bool) error {
	if sign {
		// -s implies annotated; always provide -m so git does not open an editor. GPG signing can
		// prompt via pinentry, so this runs interactively (T260).
		return g.runInteractive("git", "tag", "-s", tag, "-m", msg)
	}
	if annotated {
		return g.run("git", "tag", "-a", tag, "-m", msg)
	}
	return g.run("git", "tag", tag)
}

// atomicUnsupported is how git refuses --atomic when the server does not advertise the capability.
// git stops there, before it sends anything.
const atomicUnsupported = "does not support --atomic push"

// pushRelease pushes what this run has for origin: the branch when branchPending (the changelog
// commit), and tag when it is set. Both go in one `git push --atomic` when the commit and tag push
// options are equal, so the server takes both refs or neither (ADR-0083). Different options need
// two pushes, the branch first, since one push carries one set of options; a server without atomic
// push gets the same two pushes, reported in the returned sub-lines. A single ref is pushed without
// --atomic. The tag goes by its full ref: a branch with the same name would make the bare name
// ambiguous ("src refspec … matches more than one"). When a push fails, the tag this run created is
// deleted locally, so the same command can run again, and the error says what reached origin.
func (g *gitHelper) pushRelease(tag string, commitOpts, tagOpts []string) ([]string, error) {
	g.pushed = false
	tagRef := "refs/tags/" + tag
	switch {
	case g.branchPending && tag != "":
		var subs []string
		if slices.Equal(commitOpts, tagOpts) {
			_, stderr, err := g.runner.Run("git", pushArgs(true, commitOpts, g.commitPushRef(), tagRef)...)
			if err == nil {
				g.pushed = true
				return nil, nil
			}
			if !strings.Contains(stderr+err.Error(), atomicUnsupported) {
				return nil, g.pushFailed(tag, err)
			}
			subs = append(subs, "the remote does not support atomic pushes: pushed the branch, then the tag")
		}
		if err := g.run("git", pushArgs(false, commitOpts, g.commitPushRef())...); err != nil {
			return nil, g.pushFailed(tag, err)
		}
		g.pushed = true
		if err := g.run("git", pushArgs(false, tagOpts, tagRef)...); err != nil {
			return nil, g.pushFailed(tag, err)
		}
		return subs, nil
	case g.branchPending:
		if err := g.run("git", pushArgs(false, commitOpts, g.commitPushRef())...); err != nil {
			return nil, g.pushFailed("", err)
		}
		g.pushed = true
	case tag != "":
		if err := g.run("git", pushArgs(false, tagOpts, tagRef)...); err != nil {
			return nil, g.pushFailed(tag, err)
		}
	}
	return nil, nil
}

// pushError is a failed release push: git's error, then where the release stands.
type pushError struct {
	err   error
	state string
}

func (e *pushError) Error() string { return fmt.Sprintf("git push: %v\n%s", e.err, e.state) }

func (e *pushError) Unwrap() error { return e.err }

// pushFailed deletes the local tag this run created, when there is one, and describes what reached
// origin, what is only local, and the command that finishes the release.
func (g *gitHelper) pushFailed(tag string, err error) error {
	tagDeleted := tag != "" && g.run("git", "tag", "-d", tag) == nil

	var where, rerun string
	switch {
	case !g.branchPending:
		where = fmt.Sprintf("nothing was pushed: the tag %s was not pushed", tag)
		rerun = "run the same heraut command again"
	case g.pushed:
		commit, branch := g.releaseCommit(), g.branchName()
		where = fmt.Sprintf("%s on origin has %s, but the tag %s was not pushed", branch, commit, tag)
		rerun = "run the same heraut command again from the new tip of " + branch
	default:
		commit, branch := g.releaseCommit(), g.branchName()
		where = fmt.Sprintf("nothing was pushed: %s is only on your local %s", commit, branch)
		rerun = "run the same heraut command again"
	}

	var next string
	switch {
	case tag == "":
		next = rerun + " to push it"
	case !tagDeleted:
		next = fmt.Sprintf("the local tag %s is still there: delete it (git tag -d %s), then %s", tag, tag, rerun)
	default:
		next = fmt.Sprintf("heraut deleted its local tag %s: %s to finish the release", tag, rerun)
	}
	return &pushError{err: err, state: where + "; " + next + "."}
}

// releaseCommit names HEAD, the release commit, for messages: with its short hash when git gives it.
func (g *gitHelper) releaseCommit() string {
	out, _, err := g.runner.Run("git", "rev-parse", "--short", "HEAD")
	if sha := strings.TrimSpace(out); err == nil && sha != "" {
		return "the release commit " + sha
	}
	return "the release commit"
}

// branchName names the branch the release commit goes to, for messages: the CI branch from a
// detached HEAD, else the checked-out branch.
func (g *gitHelper) branchName() string {
	if g.pushBranch != "" {
		return g.pushBranch
	}
	if g.currentBranch == "" {
		g.currentBranch = "the branch"
		out, _, err := g.runner.Run("git", "symbolic-ref", "--short", "-q", "HEAD")
		if name := strings.TrimSpace(out); err == nil && name != "" {
			g.currentBranch = name
		}
	}
	return g.currentBranch
}

// pushArgs builds `push [--atomic] [--push-option=<v>…] origin <ref>…`. Each option is one
// --push-option=<v> argument, so a value starting with "-" is never read as a flag (ADR-0079).
func pushArgs(atomic bool, pushOptions []string, refs ...string) []string {
	args := []string{"push"}
	if atomic {
		args = append(args, "--atomic")
	}
	for _, o := range pushOptions {
		args = append(args, "--push-option="+o)
	}
	return append(append(args, "origin"), refs...)
}

// withPushOptions appends a push's options to its [dry-run] line, as git receives them.
func withPushOptions(line string, pushOptions []string) string {
	if len(pushOptions) == 0 {
		return line
	}
	flags := make([]string, len(pushOptions))
	for i, o := range pushOptions {
		flags[i] = "--push-option=" + o
	}
	return line + " (" + strings.Join(flags, " ") + ")"
}

func commitMessage(template, version string) string {
	if template == "" {
		template = defaultCommitMessage
	}
	return strings.ReplaceAll(template, "${version}", version)
}
