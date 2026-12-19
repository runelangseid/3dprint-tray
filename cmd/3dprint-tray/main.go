package main

import (
	"os"

	"3dprint-tray/internal/tray"
)

func main() {
	if err := tray.Run(); err != nil {
		tray.ShowError(err.Error())
		os.Exit(1)
	}
}
