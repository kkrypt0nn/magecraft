package main

import "github.com/kkrypt0nn/magecraft"

func main() {
	if err := magecraft.Helm.AddRepo("traefik", "https://traefik.github.io/charts", false); err != nil {
		panic(err)
	}
}
