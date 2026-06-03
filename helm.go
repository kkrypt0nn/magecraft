package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type helmCommands struct{}

// Helm provides methods for common helm commands
var Helm helmCommands

// AddRepo adds a Helm repository
func (helmCommands) AddRepo(name, url string, forceUpdate bool) error {
	if name == "" {
		return fmt.Errorf("repo name is required")
	}
	if url == "" {
		return fmt.Errorf("repo url is required")
	}

	args := []string{
		"repo", "add",
		name, url,
	}

	if forceUpdate {
		args = append(args, "--force-update")
	}

	return sh.RunV("helm", args...)
}

// RemoveRepo removes a Helm repository
func (helmCommands) RemoveRepo(name string) error {
	if name == "" {
		return fmt.Errorf("repo name is required")
	}

	return sh.RunV("helm", "repo", "remove", name)
}

// UpdateRepos updates all Helm repositories
func (helmCommands) UpdateRepos() error {
	return sh.RunV("helm", "repo", "update")
}

// Uninstall uninstalls a Helm release
func (helmCommands) Uninstall(releaseName string, namespace *string) error {
	if releaseName == "" {
		return fmt.Errorf("release name is required")
	}

	args := []string{"uninstall", releaseName}

	if namespace != nil {
		args = append(args, "--namespace", *namespace)
	}

	return sh.RunV("helm", args...)
}

// HelmUpgradeOpts are the options that can be passed to the `Upgrade` method
type HelmUpgradeOpts struct {
	Install           bool
	ReleaseName       string
	RepoName          string
	ChartName         string
	ChartFile         string
	Version           *string
	Namespace         *string
	CreateNamespace   bool
	DisableServerSide bool
	ValuesFile        *string
	Values            map[string]string
	StringValues      map[string]string
}

// Upgrade installs or upgrades a Helm release
func (helmCommands) Upgrade(opts HelmUpgradeOpts) error {
	if opts.ReleaseName == "" {
		return fmt.Errorf("release name is required")
	}

	var chart string
	if opts.ChartFile != "" {
		chart = opts.ChartFile
	} else {
		if opts.RepoName == "" || opts.ChartName == "" {
			return fmt.Errorf("repo and chart name are required when chart file is not specified")
		}
		chart = fmt.Sprintf("%s/%s", opts.RepoName, opts.ChartName)
	}

	args := []string{"upgrade"}

	if opts.Install {
		args = append(args, "--install")
	}

	args = append(
		args,
		opts.ReleaseName,
		chart,
	)

	if opts.Version != nil {
		args = append(args, "--version", *opts.Version)
	}

	if opts.Namespace != nil {
		args = append(args, "--namespace", *opts.Namespace)
	}

	if opts.CreateNamespace {
		args = append(args, "--create-namespace")
	}

	if opts.DisableServerSide {
		args = append(args, "--server-side=false")
	}

	if opts.ValuesFile != nil {
		args = append(args, "--values", *opts.ValuesFile)
	}

	for k, v := range opts.Values {
		args = append(args, "--set", fmt.Sprintf("%s=%s", k, v))
	}

	for k, v := range opts.StringValues {
		args = append(args, "--set-string", fmt.Sprintf("%s=%s", k, v))
	}

	return sh.RunV("helm", args...)
}
