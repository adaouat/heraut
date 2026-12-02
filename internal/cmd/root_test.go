package cmd_test

import (
	"testing"

	"github.com/adaouat/heraut/internal/cmd"
	"github.com/stretchr/testify/assert"
)

func TestNewRootCmd(t *testing.T) {
	root := cmd.NewRootCmd("dev")
	if root == nil {
		t.Fatal("NewRootCmd() returned nil")
	}
	if root.Use != "heraut" {
		t.Errorf("Use = %q, want %q", root.Use, "heraut")
	}
	if root.Short == "" {
		t.Error("Short description is empty")
	}

	flags := root.PersistentFlags()
	for _, name := range []string{"config", "verbose"} {
		if flags.Lookup(name) == nil {
			t.Errorf("persistent flag %q not registered", name)
		}
	}
	for _, name := range []string{"dry-run", "env", "force", "offline"} {
		if flags.Lookup(name) != nil {
			t.Errorf("persistent flag %q should be scoped to the commands that use it, not root", name)
		}
	}
}

func TestNewRootCmd_RegistersWhatsNew(t *testing.T) {
	root := cmd.NewRootCmd("v1.0.0")
	for _, c := range root.Commands() {
		if c.Name() == "whatsnew" {
			return
		}
	}
	t.Error("whatsnew subcommand not registered")
}

func TestRootCmd_NoCliffCommand(t *testing.T) {
	root := cmd.NewRootCmd("dev")
	for _, c := range root.Commands() {
		assert.NotEqual(t, "cliff", c.Name(), "heraut cliff must be removed (Phase B)")
	}
}

// Every visible root command belongs to a declared group: fang lists ungrouped commands above all
// groups, and cobra panics at run time on a group id it doesn't know.
func TestRootCmd_GroupsEveryCommand(t *testing.T) {
	root := cmd.NewRootCmd("dev")
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()

	var titles []string
	for _, g := range root.Groups() {
		titles = append(titles, g.Title)
	}
	assert.Equal(t, []string{"Release", "Commits", "Setup", "More"}, titles, "groups in the order a user needs them")

	got := map[string][]string{}
	for _, c := range root.Commands() {
		if c.Hidden {
			continue
		}
		if !assert.True(t, root.ContainsGroup(c.GroupID), "%s: group %q is not declared", c.Name(), c.GroupID) {
			continue
		}
		got[c.GroupID] = append(got[c.GroupID], c.Name())
	}
	assert.Equal(t, map[string][]string{
		"release": {"changelog", "notes", "release", "version"},
		"commits": {"commit"},
		"setup":   {"check", "init", "skill"},
		"more":    {"completion", "help", "whatsnew"},
	}, got)
}
