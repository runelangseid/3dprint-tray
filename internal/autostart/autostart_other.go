// +build !windows

package autostart

import "fmt"

func Enabled() (bool, error) {
	return false, nil
}

func Set(bool) error {
	return fmt.Errorf("oppstart støttes bare på Windows")
}

func Refresh() error {
	return nil
}
