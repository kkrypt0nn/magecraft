package magecraft

import (
	"fmt"
	"strings"

	"github.com/magefile/mage/sh"
)

type goCommands struct{}

// Go provides methods for common go commands
var Go goCommands

// GoBuildOpts are the options that can be passed to the `Build` method
type GoBuildOpts struct {
	Target    string
	Output    string
	LdFlags   []string
	Tags      []string
	ExtraArgs []string
}

// Build builds a Go binary
func (goCommands) Build(opts GoBuildOpts) error {
	if opts.Target == "" {
		return fmt.Errorf("target is required")
	}

	args := []string{"build"}

	if opts.Output != "" {
		args = append(args, "-o", opts.Output)
	}

	if len(opts.LdFlags) > 0 {
		args = append(args, "-ldflags", strings.Join(opts.LdFlags, " "))
	}

	if len(opts.Tags) > 0 {
		args = append(args, "-tags", strings.Join(opts.Tags, ","))
	}

	args = append(args, opts.Target)
	args = append(args, opts.ExtraArgs...)

	return sh.RunV("go", args...)
}

// GoRunOpts are the options that can be passed to the Run method
type GoRunOpts struct {
	Target    string
	Tags      []string
	ExtraArgs []string
}

// Run runs a Go program
func (goCommands) Run(opts GoRunOpts) error {
	if opts.Target == "" {
		return fmt.Errorf("target is required")
	}

	args := []string{"run"}

	if len(opts.Tags) > 0 {
		args = append(args, "-tags", strings.Join(opts.Tags, ","))
	}

	args = append(args, opts.Target)
	args = append(args, opts.ExtraArgs...)

	return sh.RunV("go", args...)
}
