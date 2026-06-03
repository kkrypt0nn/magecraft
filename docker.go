package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type dockerCommands struct{}

var Docker dockerCommands

type DockerBuildImageOpts struct {
	Dockerfile   string
	ImageName    string
	ImageVersion string
	Context      string
	BuildArgs    map[string]string
}

func (dockerCommands) BuildImage(opts DockerBuildImageOpts) error {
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

	return sh.RunV("docker", args...)
}

type DockerRunContainerOpts struct {
	Name      string
	Image     string
	Ports     []string
	Volumes   []string
	Env       map[string]string
	ExtraArgs []string
}

func (dockerCommands) RunContainer(opts DockerRunContainerOpts) error {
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
	args = append(args, opts.ExtraArgs...)

	return sh.RunV("docker", args...)
}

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

func (dockerCommands) StopContainer(name string) error {
	return sh.RunV("docker", "stop", name)
}

func (dockerCommands) RemoveContainer(name string, force bool) error {
	args := []string{"rm"}

	if force {
		args = append(args, "-f")
	}

	args = append(args, name)

	return sh.RunV("docker", args...)
}
