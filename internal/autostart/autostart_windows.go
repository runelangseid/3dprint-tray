// +build windows

package autostart

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	runPath            = `Software\Microsoft\Windows\CurrentVersion\Run`
	valueName          = "3dprint-tray"
	legacyValueName    = "Heat Button"
	shortcutName       = "3dprint-tray.lnk"
	legacyShortcutName = "Heat Button.lnk"

	keyQueryValue     = 0x0001
	keySetValue       = 0x0002
	regSZ             = 1
	errorFileNotFound = 2
)

var (
	advapi32         = syscall.NewLazyDLL("advapi32.dll")
	pRegOpenKeyEx    = advapi32.NewProc("RegOpenKeyExW")
	pRegQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	pRegSetValueEx   = advapi32.NewProc("RegSetValueExW")
	pRegDeleteValue  = advapi32.NewProc("RegDeleteValueW")
	pRegCloseKey     = advapi32.NewProc("RegCloseKey")
)

func Enabled() (bool, error) {
	if shortcutExists(shortcutName) || shortcutExists(legacyShortcutName) {
		return true, nil
	}
	_, ok, err := readRun(valueName)
	if err != nil || ok {
		return ok, err
	}
	_, ok, err = readRun(legacyValueName)
	return ok, err
}

func Set(enabled bool) error {
	if enabled {
		exe, err := executable()
		if err != nil {
			return err
		}
		if err := writeRun(valueName, commandFor(exe)); err != nil {
			return err
		}
		if err := deleteRun(legacyValueName); err != nil {
			return err
		}
		return removeShortcuts()
	}
	if err := deleteRun(valueName); err != nil {
		return err
	}
	if err := deleteRun(legacyValueName); err != nil {
		return err
	}
	return removeShortcuts()
}

func Refresh() error {
	on, err := Enabled()
	if err != nil || !on {
		return err
	}
	return Set(true)
}

func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("fant ikke programfila: %v", err)
	}
	abs, err := filepath.Abs(exe)
	if err != nil {
		return exe, nil
	}
	return abs, nil
}

func commandFor(exe string) string {
	exe = strings.Trim(exe, `"`)
	return `"` + exe + `"`
}

func shortcutPath(name string) string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return ""
	}
	return filepath.Join(appdata, `Microsoft\Windows\Start Menu\Programs\Startup`, name)
}

func shortcutExists(name string) bool {
	path := shortcutPath(name)
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func removeShortcuts() error {
	for _, name := range []string{shortcutName, legacyShortcutName} {
		if err := removeShortcut(name); err != nil {
			return err
		}
	}
	return nil
}

func removeShortcut(name string) error {
	path := shortcutPath(name)
	if path == "" {
		return nil
	}
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("klarte ikke å fjerne snarveien i oppstart: %v", err)
	}
	return nil
}

func hkeyCurrentUser() uintptr {
	return ^uintptr(0x7ffffffe)
}

func openRun(access uint32) (syscall.Handle, error) {
	path, err := syscall.UTF16PtrFromString(runPath)
	if err != nil {
		return 0, err
	}
	var key syscall.Handle
	r, _, _ := pRegOpenKeyEx.Call(
		hkeyCurrentUser(),
		uintptr(unsafe.Pointer(path)),
		0,
		uintptr(access),
		uintptr(unsafe.Pointer(&key)),
	)
	runtime.KeepAlive(path)
	if r != 0 {
		return 0, fmt.Errorf("klarte ikke å åpne oppstartsregisteret: %w", syscall.Errno(r))
	}
	return key, nil
}

func readRun(value string) (string, bool, error) {
	key, err := openRun(keyQueryValue)
	if err != nil {
		return "", false, err
	}
	defer pRegCloseKey.Call(uintptr(key))

	name, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return "", false, err
	}
	var typ, size uint32
	r, _, _ := pRegQueryValueEx.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	runtime.KeepAlive(name)
	if r == errorFileNotFound {
		return "", false, nil
	}
	if r != 0 {
		return "", false, fmt.Errorf("klarte ikke å lese oppstart: %w", syscall.Errno(r))
	}
	if size == 0 {
		return "", false, nil
	}
	buf := make([]uint16, (size+1)/2)
	r, _, _ = pRegQueryValueEx.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	runtime.KeepAlive(name)
	runtime.KeepAlive(buf)
	if r == errorFileNotFound {
		return "", false, nil
	}
	if r != 0 {
		return "", false, fmt.Errorf("klarte ikke å lese oppstart: %w", syscall.Errno(r))
	}
	got := strings.TrimSpace(syscall.UTF16ToString(buf))
	return got, got != "", nil
}

func writeRun(value, command string) error {
	key, err := openRun(keySetValue)
	if err != nil {
		return err
	}
	defer pRegCloseKey.Call(uintptr(key))

	name, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return err
	}
	data, err := syscall.UTF16FromString(command)
	if err != nil {
		return err
	}
	r, _, _ := pRegSetValueEx.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(name)),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)*2),
	)
	runtime.KeepAlive(name)
	runtime.KeepAlive(data)
	if r != 0 {
		return fmt.Errorf("klarte ikke å lagre oppstart: %w", syscall.Errno(r))
	}
	return nil
}

func deleteRun(value string) error {
	key, err := openRun(keySetValue)
	if err != nil {
		return err
	}
	defer pRegCloseKey.Call(uintptr(key))

	name, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return err
	}
	r, _, _ := pRegDeleteValue.Call(uintptr(key), uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if r != 0 && r != errorFileNotFound {
		return fmt.Errorf("klarte ikke å fjerne oppstart: %w", syscall.Errno(r))
	}
	return nil
}
