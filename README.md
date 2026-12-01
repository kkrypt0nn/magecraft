# magecraft

[![Go Reference Badge](https://pkg.go.dev/badge/github.com/kkrypt0nn/magecraft.svg)](https://pkg.go.dev/github.com/kkrypt0nn/magecraft)
[![Last Commit Badge](https://img.shields.io/github/last-commit/kkrypt0nn/magecraft)](https://github.com/kkrypt0nn/magecraft/commits/main)
[![Conventional Commits Badge](https://img.shields.io/badge/Conventional%20Commits-1.0.0-%23FE5196?logo=conventionalcommits&logoColor=white)](https://conventionalcommits.org/en/v1.0.0/)
[![Discord Server Badge](https://img.shields.io/discord/1358456011316396295?logo=discord)](https://discord.gg/xj6y5ZaTMr)

A small Go module to make it easier and quicker to execute commands for use with [Magefiles](https://magefile.org).

## Getting Started

### Installation

```bash
go get -u github.com/kkrypt0nn/magecraft
```

### Example Usage

```go
package main

import "github.com/kkrypt0nn/magecraft"

func main() {
	if err := magecraft.Docker.RunContainer(magecraft.DockerRunContainerOpts{
		Name:  "sftp",
		Image: "atmoz/sftp",
		Ports: []string{"2222:22"},
	}, "foo:bar:::baz"); err != nil {
		panic(err)
	}
}
```

## Supported Commands

### Binary

| Method                                | Command           |
| ------------------------------------- | ----------------- |
| `Binary.Run(path, env, extraArgs...)` | Executes a binary |

### Cargo

| Method                                     | Command             |
| ------------------------------------------ | ------------------- |
| `Cargo.Build(extraArgs...)`                | `cargo build ...`   |
| `Cargo.Check(extraArgs...)`                | `cargo check ...`   |
| `Cargo.Run(extraArgs...)`                  | `cargo run ...`     |
| `Cargo.Test(extraArgs...)`                 | `cargo test ...`    |
| `Cargo.Clean(extraArgs...)`                | `cargo clean ...`   |
| `Cargo.Publish(extraArgs...)`              | `cargo publish ...` |
| `Cargo.Install(packageName, extraArgs...)` | `cargo install ...` |
| `Cargo.Add(dependency, extraArgs...)`      | `cargo add ...`     |
| `Cargo.Remove(dependency, extraArgs...)`   | `cargo remove ...`  |

### Docker

| Method                                       | Command              |
| -------------------------------------------- | -------------------- |
| `Docker.BuildImage(opts, extraArgs...)`      | `docker build ...`   |
| `Docker.RunContainer(opts, extraArgs...)`    | `docker run ...`     |
| `Docker.ExecInContainer(name, extraArgs...)` | `docker exec ...`    |
| `Docker.StopContainer(name)`                 | `docker stop ...`    |
| `Docker.RemoveContainer(name, force)`        | `docker rm [-f] ...` |

### Git

| Method                                              | Command                            |
| --------------------------------------------------- | ---------------------------------- |
| `Git.Init(directory, extraArgs...)`                 | `git init ...`                     |
| `Git.Clone(opts, extraArgs...)`                     | `git clone ...`                    |
| `Git.Checkout(branch, extraArgs...)`                | `git checkout ...`                 |
| `Git.Pull(remote, branch, extraArgs...)`            | `git pull ...`                     |
| `Git.Push(remote, branch, force, extraArgs...)`     | `git push ...`                     |
| `Git.Fetch(remote, extraArgs...)`                   | `git fetch ...`                    |
| `Git.Add(files...)`                                 | `git add ...`                      |
| `Git.Commit(message, all, amend, extraArgs...)`     | `git commit ...`                   |
| `Git.TagCreate(name, message, force, extraArgs...)` | `git tag ...`                      |
| `Git.TagDelete(name)`                               | `git tag -d ...`                   |
| `Git.TagPush(tag, remote)`                          | `git push ...`                     |
| `Git.BranchCreate(name, force, extraArgs...)`       | `git branch ...`                   |
| `Git.BranchDelete(name, force)`                     | `git branch -d/-D ...`             |
| `Git.Merge(branch, extraArgs...)`                   | `git merge ...`                    |
| `Git.MergeAbort()`                                  | `git merge --abort`                |
| `Git.Reset(mode, target, extraArgs...)`             | `git reset ...`                    |
| `Git.Clean(extraArgs...)`                           | `git clean ...`                    |
| `Git.CherryPick(commit, extraArgs...)`              | `git cherry-pick ...`              |
| `Git.Rebase(branch, extraArgs...)`                  | `git rebase ...`                   |
| `Git.RebaseAbort()`                                 | `git rebase --abort`               |
| `Git.ApplyPatch(patch, extraArgs...)`               | `git apply ...`                    |
| `Git.SetUpstream(remote, branch)`                   | `git branch --set-upstream-to ...` |
| `Git.RemoteAdd(name, url)`                          | `git remote add ...`               |
| `Git.RemoteRemove(name)`                            | `git remote remove ...`            |
| `Git.RemoteRename(oldName, newName)`                | `git remote rename ...`            |
| `Git.Revert(commit, extraArgs...)`                  | `git revert ...`                   |

### Go

| Method                         | Command        |
| ------------------------------ | -------------- |
| `Go.Build(opts, extraArgs...)` | `go build ...` |
| `Go.Run(opts, extraArgs...)`   | `go run ...`   |

### Helm

| Method                                   | Command                |
| ---------------------------------------- | ---------------------- |
| `Helm.AddRepo(name, url, forceUpdate)`   | `helm repo add ...`    |
| `Helm.RemoveRepo(name)`                  | `helm repo remove ...` |
| `Helm.UpdateRepos()`                     | `helm repo update`     |
| `Helm.Uninstall(releaseName, namespace)` | `helm uninstall ...`   |
| `Helm.Upgrade(opts, extraArgs...)`       | `helm upgrade ...`     |

### Kubectl

| Method                                              | Command                          |
| --------------------------------------------------- | -------------------------------- |
| `Kubectl.Apply(opts, extraArgs...)`                 | `kubectl apply ...`              |
| `Kubectl.Delete(opts, extraArgs...)`                | `kubectl delete ...`             |
| `Kubectl.Wait(opts, extraArgs...)`                  | `kubectl wait ...`               |
| `Kubectl.CreateNamespace(name)`                     | `kubectl create namespace ...`   |
| `Kubectl.DeleteNamespace(name)`                     | `kubectl delete namespace ...`   |
| `Kubectl.UseContext(name)`                          | `kubectl config use-context ...` |
| `Kubectl.SetNamespace(namespace)`                   | `kubectl config set-context ...` |
| `Kubectl.RolloutRestart(resource, name, namespace)` | `kubectl rollout restart ...`    |
| `Kubectl.RolloutUndo(resource, name, namespace)`    | `kubectl rollout undo ...`       |
| `Kubectl.Exec(opts)`                                | `kubectl exec ...`               |
| `Kubectl.Label(opts)`                               | `kubectl label ...`              |

### Make

| Method                                      | Command    |
| ------------------------------------------- | ---------- |
| `Make.Run(target, directory, extraArgs...)` | `make ...` |

### Minikube

| Method                               | Command                   |
| ------------------------------------ | ------------------------- |
| `Minikube.Start(opts, extraArgs...)` | `minikube start ...`      |
| `Minikube.LoadImage(image)`          | `minikube image load ...` |
| `Minikube.Stop()`                    | `minikube stop`           |
| `Minikube.Delete()`                  | `minikube delete`         |

### NPM

| Method                                                    | Command             |
| --------------------------------------------------------- | ------------------- |
| `NPM.Run(script, extraArgs...)`                           | `npm run ...`       |
| `NPM.Install(packageName, global, saveDev, extraArgs...)` | `npm install ...`   |
| `NPM.Uninstall(packageName, global, extraArgs...)`        | `npm uninstall ...` |
| `NPM.Update(packageName, extraArgs...)`                   | `npm update ...`    |
| `NPM.CI(extraArgs...)`                                    | `npm ci ...`        |
| `NPM.Publish(tag, access, extraArgs...)`                  | `npm publish ...`   |

## License

This library was made with 💜 by Krypton and is under the [MIT License](./LICENSE.md).
