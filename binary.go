package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type binaryCommands struct{}

// Binary provides methods for common binary commands
var Binary binaryCommands

// Run runs a binary
func (binaryCommands) Run(path string, env map[string]string, extraArgs ...string) error {
	if path == "" {
		return fmt.Errorf("binary path is required")
	}

	return sh.RunWithV(env, path, extraArgs...)
}
