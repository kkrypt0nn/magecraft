package magecraft

import (
	"fmt"
	"strings"

	"github.com/magefile/mage/sh"
)

type kubectlCommands struct{}

// Kubectl provides methods for common kubectl commands
var Kubectl kubectlCommands

// KubectlApplyOpts are the options that can be passed to the `Apply` method
type KubectlApplyOpts struct {
	File       string
	Namespace  string
	ServerSide bool
	DryRun     string
	Recursive  bool
}

// Apply applies Kubernetes manifests
func (kubectlCommands) Apply(opts KubectlApplyOpts, extraArgs ...string) error {
	if opts.File == "" {
		return fmt.Errorf("file is required")
	}

	args := []string{"apply", "-f", opts.File}

	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}

	if opts.ServerSide {
		args = append(args, "--server-side")
	}

	if opts.DryRun != "" {
		args = append(args, "--dry-run", opts.DryRun)
	}

	if opts.Recursive {
		args = append(args, "-R")
	}

	args = append(args, extraArgs...)

	return sh.RunV("kubectl", args...)
}

// KubectlDeleteOpts are the options that can be passed to the `Delete` method
type KubectlDeleteOpts struct {
	File           string
	Resource       string
	Name           string
	Namespace      string
	IgnoreNotFound bool
}

// Delete deletes Kubernetes resources
func (kubectlCommands) Delete(opts KubectlDeleteOpts, extraArgs ...string) error {
	if opts.File == "" {
		return fmt.Errorf("file is required")
	}
	if opts.Resource == "" {
		return fmt.Errorf("resource is required")
	}

	args := []string{"delete"}

	if opts.File != "" {
		args = append(args, "-f", opts.File)
	} else {
		args = append(args, opts.Resource)

		if opts.Name != "" {
			args = append(args, opts.Name)
		}
	}

	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}

	if opts.IgnoreNotFound {
		args = append(args, "--ignore-not-found")
	}

	args = append(args, extraArgs...)

	return sh.RunV("kubectl", args...)
}

// KubectlWaitOpts are the options that can be passed to the `Wait` method
type KubectlWaitOpts struct {
	Resource  string
	Name      string
	Namespace string
	Condition string
	Timeout   string
}

// Wait waits for a Kubernetes resource condition
func (kubectlCommands) Wait(opts KubectlWaitOpts, extraArgs ...string) error {
	if opts.Resource == "" {
		return fmt.Errorf("resource is required")
	}
	if opts.Condition == "" {
		return fmt.Errorf("condition is required")
	}

	args := []string{
		"wait",
		opts.Resource,
		"--for=" + opts.Condition,
	}

	if opts.Name != "" {
		args = append(args, "--selector", opts.Name)
	}

	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}

	if opts.Timeout != "" {
		args = append(args, "--timeout", opts.Timeout)
	}

	args = append(args, extraArgs...)

	return sh.RunV("kubectl", args...)
}

// CreateNamespace creates a Kubernetes namespace
func (kubectlCommands) CreateNamespace(name string) error {
	if name == "" {
		return fmt.Errorf("namespace name is required")
	}

	return sh.RunV("kubectl", "create", "namespace", name)
}

// DeleteNamespace deletes a Kubernetes namespace
func (kubectlCommands) DeleteNamespace(name string) error {
	if name == "" {
		return fmt.Errorf("namespace name is required")
	}

	return sh.RunV("kubectl", "delete", "namespace", name)
}

// UseContext switches the current Kubernetes context
func (kubectlCommands) UseContext(name string) error {
	if name == "" {
		return fmt.Errorf("context name is required")
	}

	return sh.RunV("kubectl", "config", "use-context", name)
}

// SetNamespace sets the namespace for the current context
func (kubectlCommands) SetNamespace(namespace string) error {
	if namespace == "" {
		return fmt.Errorf("namespace is required")
	}

	return sh.RunV("kubectl", "config", "set-context", "--current", "--namespace", namespace)
}

// RolloutRestart restarts a Kubernetes resource
func (kubectlCommands) RolloutRestart(resource, name, namespace string) error {
	if resource == "" {
		return fmt.Errorf("resource is required")
	}
	if name == "" {
		return fmt.Errorf("name is required")
	}

	args := []string{"rollout", "restart", resource + "/" + name}

	if namespace != "" {
		args = append(args, "--namespace", namespace)
	}

	return sh.RunV("kubectl", args...)
}

// RolloutUndo rolls back a Kubernetes resource
func (kubectlCommands) RolloutUndo(resource, name, namespace string) error {
	if resource == "" {
		return fmt.Errorf("resource is required")
	}
	if name == "" {
		return fmt.Errorf("name is required")
	}

	args := []string{"rollout", "undo", resource + "/" + name}

	if namespace != "" {
		args = append(args, "--namespace", namespace)
	}

	return sh.RunV("kubectl", args...)
}

// KubectlExecOpts are the options that can be passed to the `Exec` method
type KubectlExecOpts struct {
	Pod       string
	Container string
	Namespace string
	Command   []string
	TTY       bool
}

// Exec executes a command in a container
func (kubectlCommands) Exec(opts KubectlExecOpts) error {
	if opts.Pod == "" {
		return fmt.Errorf("pod is required")
	}
	if len(opts.Command) == 0 {
		return fmt.Errorf("command is required")
	}

	args := []string{"exec", opts.Pod}

	if opts.Container != "" {
		args = append(args, "--container", opts.Container)
	}

	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}

	args = append(args, "-i")

	if opts.TTY {
		args = append(args, "-t")
	}

	args = append(args, "--")
	args = append(args, opts.Command...)

	return sh.RunV("kubectl", args...)
}

// KubectlLabelOpts are the options that can be passed to the `Label` method
type KubectlLabelOpts struct {
	Resource  string
	Name      string
	Label     string
	Namespace string
}

// Label adds or updates labels on a Kubernetes resource
func (kubectlCommands) Label(opts KubectlLabelOpts) error {
	if opts.Resource == "" {
		return fmt.Errorf("resource is required")
	}
	if opts.Name == "" {
		return fmt.Errorf("name is required")
	}
	if opts.Label == "" {
		return fmt.Errorf("label is required")
	}
	if !strings.Contains(opts.Label, "=") {
		return fmt.Errorf("label must be in key=value format")
	}

	args := []string{"label", opts.Resource, opts.Name, opts.Label}

	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}

	return sh.RunV("kubectl", args...)
}
