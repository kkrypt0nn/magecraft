package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type makeCommands struct{}

// Make provides methods for common make commands
var Make makeCommands

// Run executes a Make target
func (makeCommands) Run(target, directory string, extraArgs ...string) error {
	if target == "" {
		return fmt.Errorf("target is required")
	}

	args := []string{}

	if directory != "" {
		args = append(args, "-C", directory)
	}

	args = append(args, target)

	args = append(args, extraArgs...)

	return sh.RunV("make", args...)
}
