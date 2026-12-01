package magecraft

import (
	"fmt"

	"github.com/magefile/mage/sh"
)

type gitCommands struct{}

// Git provides methods for common git commands
var Git gitCommands

// Init initializes a Git repository
func (gitCommands) Init(directory string, extraArgs ...string) error {
	args := []string{"init"}

	if directory != "" {
		args = append(args, directory)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// GitCloneOpts are the options that can be passed to the `Clone` method
type GitCloneOpts struct {
	URL               string
	Directory         string
	Branch            string
	Depth             int
	RecurseSubmodules bool
}

// Clone clones a Git repository
func (gitCommands) Clone(opts GitCloneOpts, extraArgs ...string) error {
	if opts.URL == "" {
		return fmt.Errorf("repository URL is required")
	}

	args := []string{"clone"}

	if opts.Branch != "" {
		args = append(args, "--branch", opts.Branch)
	}

	if opts.Depth > 0 {
		args = append(args, "--depth", fmt.Sprintf("%d", opts.Depth))
	}

	if opts.RecurseSubmodules {
		args = append(args, "--recurse-submodules")
	}

	args = append(args, opts.URL)

	if opts.Directory != "" {
		args = append(args, opts.Directory)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Checkout switches to a branch or commit
func (gitCommands) Checkout(branch string, extraArgs ...string) error {
	if branch == "" {
		return fmt.Errorf("branch or commit is required")
	}

	args := []string{"checkout", branch}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Pull fetches and integrates changes from a remote repository
func (gitCommands) Pull(remote, branch string, extraArgs ...string) error {
	args := []string{"pull"}

	if remote != "" {
		args = append(args, remote)
	}

	if branch != "" {
		args = append(args, branch)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Push updates remote references along with associated objects
func (gitCommands) Push(remote, branch string, force bool, extraArgs ...string) error {
	args := []string{"push"}

	if force {
		args = append(args, "--force")
	}

	if remote != "" {
		args = append(args, remote)
	}

	if branch != "" {
		args = append(args, branch)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Fetch fetches changes from a remote repository
func (gitCommands) Fetch(remote string, extraArgs ...string) error {
	args := []string{"fetch"}

	if remote != "" {
		args = append(args, remote)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Add adds files to the Git index
func (gitCommands) Add(files ...string) error {
	if len(files) == 0 {
		return fmt.Errorf("at least one file is required")
	}

	args := []string{"add"}

	args = append(args, files...)

	return sh.RunV("git", args...)
}

// Commit records changes to the repository
func (gitCommands) Commit(message string, all, amend bool, extraArgs ...string) error {
	if message == "" && !amend {
		return fmt.Errorf("commit message is required")
	}

	args := []string{"commit"}

	if all {
		args = append(args, "--all")
	}

	if amend {
		args = append(args, "--amend")
	}

	if message != "" {
		args = append(args, "-m", message)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// TagCreate creates a Git tag
func (gitCommands) TagCreate(name, message string, force bool, extraArgs ...string) error {
	if name == "" {
		return fmt.Errorf("tag name is required")
	}

	args := []string{"tag"}

	if force {
		args = append(args, "-f")
	}

	if message != "" {
		args = append(args, "-a", name, "-m", message)
	} else {
		args = append(args, name)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// TagDelete deletes a local Git tag
func (gitCommands) TagDelete(name string) error {
	if name == "" {
		return fmt.Errorf("tag name is required")
	}

	return sh.RunV("git", "tag", "-d", name)
}

// TagPush pushes a tag to a remote repository
func (gitCommands) TagPush(tag, remote string) error {
	if tag == "" {
		return fmt.Errorf("tag is required")
	}

	if remote == "" {
		remote = "origin"
	}

	return sh.RunV("git", "push", remote, tag)
}

// BranchCreate creates a new Git branch
func (gitCommands) BranchCreate(name string, force bool, extraArgs ...string) error {
	if name == "" {
		return fmt.Errorf("branch name is required")
	}

	args := []string{"branch"}

	if force {
		args = append(args, "--force")
	}

	args = append(args, name)

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// BranchDelete deletes a local Git branch
func (gitCommands) BranchDelete(name string, force bool) error {
	if name == "" {
		return fmt.Errorf("branch name is required")
	}

	flag := "-d"

	if force {
		flag = "-D"
	}

	return sh.RunV("git", "branch", flag, name)
}

// Merge merges a branch into the current branch
func (gitCommands) Merge(branch string, extraArgs ...string) error {
	if branch == "" {
		return fmt.Errorf("branch is required")
	}

	args := []string{"merge", branch}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// MergeAbort aborts an ongoing merge
func (gitCommands) MergeAbort() error {
	return sh.RunV("git", "merge", "--abort")
}

// Reset resets the current HEAD to the specified state
func (gitCommands) Reset(mode, target string, extraArgs ...string) error {
	if mode == "" {
		mode = "--mixed"
	}

	args := []string{"reset", mode}

	if target != "" {
		args = append(args, target)
	}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Clean removes untracked files from the working tree
func (gitCommands) Clean(extraArgs ...string) error {
	args := []string{"clean"}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// CherryPick applies changes from an existing commit
func (gitCommands) CherryPick(commit string, extraArgs ...string) error {
	if commit == "" {
		return fmt.Errorf("commit is required")
	}

	args := []string{"cherry-pick", commit}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// Rebase rebases the current branch
func (gitCommands) Rebase(branch string, extraArgs ...string) error {
	if branch == "" {
		return fmt.Errorf("branch is required")
	}

	args := []string{"rebase", branch}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// RebaseAbort aborts an ongoing rebase
func (gitCommands) RebaseAbort() error {
	return sh.RunV("git", "rebase", "--abort")
}

// ApplyPatch applies a patch to files and/or the index
func (gitCommands) ApplyPatch(patch string, extraArgs ...string) error {
	if patch == "" {
		return fmt.Errorf("patch is required")
	}

	args := []string{"apply", patch}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}

// SetUpstream sets the upstream branch
func (gitCommands) SetUpstream(remote, branch string) error {
	if remote == "" {
		return fmt.Errorf("remote is required")
	}
	if branch == "" {
		return fmt.Errorf("branch is required")
	}

	return sh.RunV("git", "branch", "--set-upstream-to", remote+"/"+branch)
}

// RemoteAdd adds a remote repository
func (gitCommands) RemoteAdd(name, url string) error {
	if name == "" {
		return fmt.Errorf("remote name is required")
	}
	if url == "" {
		return fmt.Errorf("remote URL is required")
	}

	return sh.RunV("git", "remote", "add", name, url)
}

// RemoteRemove removes a remote repository
func (gitCommands) RemoteRemove(name string) error {
	if name == "" {
		return fmt.Errorf("remote name is required")
	}

	return sh.RunV("git", "remote", "remove", name)
}

// RemoteRename renames a remote repository
func (gitCommands) RemoteRename(oldName, newName string) error {
	if oldName == "" {
		return fmt.Errorf("old remote name is required")
	}
	if newName == "" {
		return fmt.Errorf("new remote name is required")
	}

	return sh.RunV("git", "remote", "rename", oldName, newName)
}

// Revert reverts an existing commit
func (gitCommands) Revert(commit string, extraArgs ...string) error {
	if commit == "" {
		return fmt.Errorf("commit is required")
	}

	args := []string{"revert", commit}

	args = append(args, extraArgs...)

	return sh.RunV("git", args...)
}
