package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type binaryCommands struct{}

var Binary binaryCommands

type BinaryBuildOpts struct {
	Path      string
	Env       map[string]string
	ExtraArgs []string
}

func (binaryCommands) Run(opts BinaryBuildOpts) error {
	if opts.Path == "" {
		return fmt.Errorf("binary path is required")
	}

	return sh.RunWithV(opts.Env, opts.Path, opts.ExtraArgs...)
}
