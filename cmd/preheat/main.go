package main

import (
	"os"

	"heat-button/internal/tray"
)

func main() {
	if err := tray.Run(); err != nil {
		tray.ShowError(err.Error())
		os.Exit(1)
	}
}
