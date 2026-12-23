package main

import (
	"fmt"

	"github.com/1Vewton/harper-go/internal/cargo"
	"github.com/1Vewton/harper-go/internal/sys"
)

func main() {
	systemInfo := sys.GetSystemInfo()
	fmt.Printf(
		"start building for platform %s",
		systemInfo,
	)
	cargoExists := cargo.CargoExists()
	if !cargoExists {
		panic(
			"this device does not have a cargo installed",
		)
	}
	err := cargo.Build(
		"./hpgo-middle-layer/Cargo.toml",
		"release",
	)
	if err != nil {
		panic(err)
	}
}
