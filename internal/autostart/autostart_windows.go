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
	runPath      = `Software\Microsoft\Windows\CurrentVersion\Run`
	valueName    = "3dprint-tray"
	shortcutName = "3dprint-tray.lnk"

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
	if shortcutExists() {
		return true, nil
	}
	_, ok, err := readRun()
	return ok, err
}

func Set(enabled bool) error {
	if enabled {
		exe, err := executable()
		if err != nil {
			return err
		}
		if err := writeRun(commandFor(exe)); err != nil {
			return err
		}
		return removeShortcut()
	}
	if err := deleteRun(); err != nil {
		return err
	}
	return removeShortcut()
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

func shortcutPath() string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return ""
	}
	return filepath.Join(appdata, `Microsoft\Windows\Start Menu\Programs\Startup`, shortcutName)
}

func shortcutExists() bool {
	path := shortcutPath()
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func removeShortcut() error {
	path := shortcutPath()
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

func readRun() (string, bool, error) {
	key, err := openRun(keyQueryValue)
	if err != nil {
		return "", false, err
	}
	defer pRegCloseKey.Call(uintptr(key))

	name, err := syscall.UTF16PtrFromString(valueName)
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
	value := strings.TrimSpace(syscall.UTF16ToString(buf))
	return value, value != "", nil
}

func writeRun(command string) error {
	key, err := openRun(keySetValue)
	if err != nil {
		return err
	}
	defer pRegCloseKey.Call(uintptr(key))

	name, err := syscall.UTF16PtrFromString(valueName)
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

func deleteRun() error {
	key, err := openRun(keySetValue)
	if err != nil {
		return err
	}
	defer pRegCloseKey.Call(uintptr(key))

	name, err := syscall.UTF16PtrFromString(valueName)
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
