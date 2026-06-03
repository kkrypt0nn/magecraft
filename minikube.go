package magecraft

import (
	"github.com/magefile/mage/sh"
)

type minikubeCommands struct{}

var Minikube minikubeCommands

func (minikubeCommands) Start() error {
	return sh.RunV("minikube", "start")
}

func (minikubeCommands) LoadImage(image string) error {
	return sh.RunV("minikube", "image", "load", image)
}

func (minikubeCommands) Delete() error {
	return sh.RunV("minikube", "delete")
}
