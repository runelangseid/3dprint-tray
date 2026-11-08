// +build !windows

package tray

import (
	"fmt"
	"os"
)

func Run() error {
	return fmt.Errorf("systemkurven er bare implementert for Windows")
}

func ShowError(text string) {
	fmt.Fprintln(os.Stderr, text)
}
