package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type cargoCommands struct{}

// Cargo provides methods for common cargo commands
var Cargo cargoCommands

// Build builds a Rust package
func (cargoCommands) Build(extraArgs ...string) error {
	args := []string{"build"}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Check checks a Rust package
func (cargoCommands) Check(extraArgs ...string) error {
	args := []string{"check"}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Run runs a Rust binary or example
func (cargoCommands) Run(extraArgs ...string) error {
	args := []string{"run"}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Test runs the Rust package tests
func (cargoCommands) Test(extraArgs ...string) error {
	args := []string{"test"}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Clean removes generated artifacts
func (cargoCommands) Clean(extraArgs ...string) error {
	args := []string{"clean"}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Publish publishes a package to the registry
func (cargoCommands) Publish(extraArgs ...string) error {
	args := []string{"publish"}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Install installs a Rust binary
func (cargoCommands) Install(packageName string, extraArgs ...string) error {
	if packageName == "" {
		return fmt.Errorf("package name is required")
	}

	args := []string{"install", packageName}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Add adds a dependency to a Cargo.toml file
func (cargoCommands) Add(dependency string, extraArgs ...string) error {
	if dependency == "" {
		return fmt.Errorf("dependency is required")
	}

	args := []string{"add", dependency}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}

// Remove removes a dependency from a Cargo.toml file
func (cargoCommands) Remove(dependency string, extraArgs ...string) error {
	if dependency == "" {
		return fmt.Errorf("dependency is required")
	}

	args := []string{"remove", dependency}

	args = append(args, extraArgs...)

	return sh.RunV("cargo", args...)
}
