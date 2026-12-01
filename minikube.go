package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type minikubeCommands struct{}

// Minikube provides methods for common minikube commands
var Minikube minikubeCommands

// MinikubeStartOpts are the options that can be passed to the `Start` method
type MinikubeStartOpts struct {
	Driver            string
	ContainerRuntime  string
	CPUs              int
	Memory            int
	DiskSize          string
	KubernetesVersion string
	CNI               string
	ExtraArgs         []string
}

// Start starts a Minikube cluster
func (minikubeCommands) Start(opts MinikubeStartOpts) error {
	args := []string{"start"}

	if opts.Driver != "" {
		args = append(args, "--driver="+opts.Driver)
	}

	if opts.ContainerRuntime != "" {
		args = append(args, "--container-runtime="+opts.ContainerRuntime)
	}

	if opts.CPUs > 0 {
		args = append(args, fmt.Sprintf("--cpus=%d", opts.CPUs))
	}

	if opts.Memory > 0 {
		args = append(args, fmt.Sprintf("--memory=%d", opts.Memory))
	}

	if opts.DiskSize != "" {
		args = append(args, "--disk-size="+opts.DiskSize)
	}

	if opts.KubernetesVersion != "" {
		args = append(args, "--kubernetes-version="+opts.KubernetesVersion)
	}

	if opts.CNI != "" {
		args = append(args, "--cni="+opts.CNI)
	}

	args = append(args, opts.ExtraArgs...)

	return sh.RunV("minikube", args...)
}

// LoadImage loads a local image into the Minikube cluster
func (minikubeCommands) LoadImage(image string) error {
	return sh.RunV("minikube", "image", "load", image)
}

// Stop stops the Minikube cluster
func (minikubeCommands) Stop() error {
	return sh.RunV("minikube", "stop")
}

// Delete deletes the Minikube cluster
func (minikubeCommands) Delete() error {
	return sh.RunV("minikube", "delete")
}
