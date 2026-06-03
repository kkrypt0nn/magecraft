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
	Target  string
	Output  *string
	LdFlags []string
	Tags    []string
}

// Build builds a Go binary
func (goCommands) Build(opts GoBuildOpts) error {
	if opts.Target == "" {
		return fmt.Errorf("target is required")
	}

	args := []string{"build"}

	if opts.Output != nil && *opts.Output != "" {
		args = append(args, "-o", *opts.Output)
	}

	if len(opts.LdFlags) > 0 {
		args = append(args, "-ldflags", strings.Join(opts.LdFlags, " "))
	}

	if len(opts.Tags) > 0 {
		args = append(args, "-tags", strings.Join(opts.Tags, ","))
	}

	args = append(args, opts.Target)

	return sh.RunV("go", args...)
}
