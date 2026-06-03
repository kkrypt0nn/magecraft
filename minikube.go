package magecraft

import (
	"github.com/magefile/mage/sh"
)

type minikubeCommands struct{}

// Minikube provides methods for common minikube commands
var Minikube minikubeCommands

// Start starts a Minikube cluster
func (minikubeCommands) Start() error {
	return sh.RunV("minikube", "start")
}

// LoadImage loads a local image into the Minikube cluster
func (minikubeCommands) LoadImage(image string) error {
	return sh.RunV("minikube", "image", "load", image)
}

// Delete deletes the Minikube cluster
func (minikubeCommands) Delete() error {
	return sh.RunV("minikube", "delete")
}
