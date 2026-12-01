package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type npmCommands struct{}

// NPM provides methods for common npm commands
var NPM npmCommands

// Run executes an npm script
func (npmCommands) Run(script string, extraArgs ...string) error {
	if script == "" {
		return fmt.Errorf("script is required")
	}

	args := []string{"run", script}

	if len(extraArgs) > 0 {
		args = append(args, "--")
		args = append(args, extraArgs...)
	}

	return sh.RunV("npm", args...)
}

// Install installs npm packages or project dependencies
func (npmCommands) Install(packageName string, global, saveDev bool, extraArgs ...string) error {
	args := []string{"install"}

	if packageName != "" {
		args = append(args, packageName)
	}

	if global {
		args = append(args, "--global")
	}

	if saveDev {
		args = append(args, "--save-dev")
	}

	args = append(args, extraArgs...)

	return sh.RunV("npm", args...)
}

// Uninstall removes an npm package
func (npmCommands) Uninstall(packageName string, global bool, extraArgs ...string) error {
	if packageName == "" {
		return fmt.Errorf("package is required")
	}

	args := []string{"uninstall", packageName}

	if global {
		args = append(args, "--global")
	}

	args = append(args, extraArgs...)

	return sh.RunV("npm", args...)
}

// Update updates npm packages
func (npmCommands) Update(packageName string, extraArgs ...string) error {
	args := []string{"update"}

	if packageName != "" {
		args = append(args, packageName)
	}

	args = append(args, extraArgs...)

	return sh.RunV("npm", args...)
}

// CI installs dependencies from the package-lock.json file
func (npmCommands) CI(extraArgs ...string) error {
	args := []string{"ci"}

	args = append(args, extraArgs...)

	return sh.RunV("npm", args...)
}

// Publish publishes a package to the npm registry
func (npmCommands) Publish(tag, access string, extraArgs ...string) error {
	args := []string{"publish"}

	if tag != "" {
		args = append(args, "--tag", tag)
	}

	if access != "" {
		args = append(args, "--access", access)
	}

	args = append(args, extraArgs...)

	return sh.RunV("npm", args...)
}
