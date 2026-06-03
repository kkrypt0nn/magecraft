package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type binaryCommands struct{}

// Binary provides methods for common binary commands
var Binary binaryCommands

// BinaryBuildOpts are the options that can be passed to the `Run` method
type BinaryBuildOpts struct {
	Path      string
	Env       map[string]string
	ExtraArgs []string
}

// Run runs a binary
func (binaryCommands) Run(opts BinaryBuildOpts) error {
	if opts.Path == "" {
		return fmt.Errorf("binary path is required")
	}

	return sh.RunWithV(opts.Env, opts.Path, opts.ExtraArgs...)
}
