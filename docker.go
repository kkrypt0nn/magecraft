package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type dockerCommands struct{}

// Docker provides methods for common docker commands
var Docker dockerCommands

// DockerBuildImageOpts are the options that can be passed to the `BuildImage` method
type DockerBuildImageOpts struct {
	Dockerfile   string
	ImageName    string
	ImageVersion string
	Context      string
	BuildArgs    map[string]string
}

// BuildImage builds a Docker image
func (dockerCommands) BuildImage(opts DockerBuildImageOpts, extraArgs ...string) error {
	if opts.ImageName == "" {
		return fmt.Errorf("image name is required")
	}
	if opts.ImageVersion == "" {
		return fmt.Errorf("image version is required")
	}

	if opts.Dockerfile == "" {
		opts.Dockerfile = "Dockerfile"
	}

	if opts.Context == "" {
		opts.Context = "."
	}

	args := []string{"build"}

	for k, v := range opts.BuildArgs {
		args = append(args, "--build-arg", fmt.Sprintf("%s=%s", k, v))
	}

	args = append(args,
		"-f", opts.Dockerfile,
		"-t", fmt.Sprintf("%s:%s", opts.ImageName, opts.ImageVersion),
		opts.Context,
	)

	args = append(args, extraArgs...)

	return sh.RunV("docker", args...)
}

// DockerRunContainerOpts are the options that can be passed to the `RunContainer` method
type DockerRunContainerOpts struct {
	Name    string
	Image   string
	Ports   []string
	Volumes []string
	Env     map[string]string
}

// RunContainer runs a Docker container
func (dockerCommands) RunContainer(opts DockerRunContainerOpts, extraArgs ...string) error {
	if opts.Name == "" {
		return fmt.Errorf("container name is required")
	}
	if opts.Image == "" {
		return fmt.Errorf("image is required")
	}

	args := []string{
		"run",
		"-d",
		"--name", opts.Name,
	}

	for _, port := range opts.Ports {
		args = append(args, "-p", port)
	}

	for _, volume := range opts.Volumes {
		args = append(args, "-v", volume)
	}

	for k, v := range opts.Env {
		args = append(args, "-e", fmt.Sprintf("%s=%s", k, v))
	}

	args = append(args, opts.Image)

	args = append(args, extraArgs...)

	return sh.RunV("docker", args...)
}

// ExecInContainer executes a command in a Docker container
func (dockerCommands) ExecInContainer(name string, extraArgs ...string) error {
	if name == "" {
		return fmt.Errorf("container name is required")
	}

	args := []string{
		"exec",
		"-ti",
		name,
	}

	args = append(args, extraArgs...)

	return sh.RunV("docker", args...)
}

// StopContainer stops a Docker container
func (dockerCommands) StopContainer(name string) error {
	if name == "" {
		return fmt.Errorf("container name is required")
	}

	return sh.RunV("docker", "stop", name)
}

// RemoveContainer removes a Docker container
func (dockerCommands) RemoveContainer(name string, force bool) error {
	if name == "" {
		return fmt.Errorf("container name is required")
	}

	args := []string{"rm"}

	if force {
		args = append(args, "-f")
	}

	args = append(args, name)

	return sh.RunV("docker", args...)
}
