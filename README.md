# magecraft

[![Go Reference Badge](https://pkg.go.dev/badge/github.com/kkrypt0nn/magecraft.svg)](https://pkg.go.dev/github.com/kkrypt0nn/magecraft)
[![Go Report Card Badge](https://goreportcard.com/badge/github.com/kkrypt0nn/magecraft)](https://goreportcard.com/report/github.com/kkrypt0nn/magecraft)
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
		ExtraArgs: []string{
			"foo:bar:::baz",
		},
	}); err != nil {
		panic(err)
	}
}
```

## Supported Commands

### Binary

| Method             | Command           |
| ------------------ | ----------------- |
| `Binary.Run(opts)` | Executes a binary |

### Docker

| Method                                  | Command              |
| --------------------------------------- | -------------------- |
| `Docker.BuildImage(opts)`               | `docker build ...`   |
| `Docker.RunContainer(opts)`             | `docker run ...`     |
| `Docker.ExecInContainer(name, args...)` | `docker exec ...`    |
| `Docker.StopContainer(name)`            | `docker stop ...`    |
| `Docker.RemoveContainer(name, force)`   | `docker rm [-f] ...` |

### Go

| Method           | Command        |
| ---------------- | -------------- |
| `Go.Build(opts)` | `go build ...` |

### Helm

| Method                                   | Command                |
| ---------------------------------------- | ---------------------- |
| `Helm.AddRepo(name, url, forceUpdate)`   | `helm repo add ...`    |
| `Helm.RemoveRepo(name)`                  | `helm repo remove ...` |
| `Helm.UpdateRepos()`                     | `helm repo update`     |
| `Helm.Uninstall(releaseName, namespace)` | `helm uninstall ...`   |
| `Helm.Upgrade(opts)`                     | `helm upgrade ...`     |

### Minikube

| Method                      | Command                   |
| --------------------------- | ------------------------- |
| `Minikube.Start()`          | `minikube start`          |
| `Minikube.LoadImage(image)` | `minikube image load ...` |
| `Minikube.Delete()`         | `minikube delete`         |

## License

This library was made with 💜 by Krypton and is under the [MIT License](./LICENSE.md).
