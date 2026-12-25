package main

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

// The user's own PATH lives in the registry. It is read and written there directly:
// setx cuts long values off, and other tools replace %NAMES% with what they mean today.

const (
	registry_text       = 1 // REG_SZ
	registry_open_text  = 2 // REG_EXPAND_SZ, may hold %NAMES%
	settings_changed    = 0x1A
	every_window        = 0xFFFF
	skip_if_not_replies = 2
)

func change_path(dir string, add bool) error {
	if dir == "" || strings.Contains(dir, ";") {
		return errors.New(dir)
	}
	name, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return err
	}
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, name, 0, syscall.KEY_READ|syscall.KEY_WRITE, &key); err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)

	old, kind, err := read_path(key)
	if err != nil {
		return err
	}
	changed := edit_path(old, dir, add)
	if changed == old {
		return nil
	}
	if err := write_path(key, changed, kind); err != nil {
		return err
	}
	// Tells the desktop, so that terminals opened from now on know the new PATH.
	area, _ := syscall.UTF16PtrFromString("Environment")
	syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(
		every_window, settings_changed, 0, uintptr(unsafe.Pointer(area)), skip_if_not_replies, 3000, 0)
	return nil
}

func read_path(key syscall.Handle) (string, uint32, error) {
	name, _ := syscall.UTF16PtrFromString("Path")
	var kind, size uint32
	err := syscall.RegQueryValueEx(key, name, nil, &kind, nil, &size)
	if err == syscall.ERROR_FILE_NOT_FOUND {
		return "", registry_open_text, nil
	}
	if err != nil {
		return "", 0, err
	}
	if kind != registry_text && kind != registry_open_text {
		return "", 0, errors.New("PATH is not a text")
	}
	if size == 0 {
		return "", kind, nil
	}
	size += 2 // room for a missing end mark
	letters := make([]uint16, size/2+1)
	if err := syscall.RegQueryValueEx(key, name, nil, &kind, (*byte)(unsafe.Pointer(&letters[0])), &size); err != nil {
		return "", 0, err
	}
	letters = letters[:size/2]
	for len(letters) > 0 && letters[len(letters)-1] == 0 {
		letters = letters[:len(letters)-1]
	}
	for _, c := range letters {
		if c == 0 { // everything after it would get lost
			return "", 0, errors.New("PATH has a break in the middle")
		}
	}
	return syscall.UTF16ToString(letters), kind, nil
}

func write_path(key syscall.Handle, value string, kind uint32) error {
	name, _ := syscall.UTF16PtrFromString("Path")
	letters, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	code, _, _ := syscall.NewLazyDLL("advapi32.dll").NewProc("RegSetValueExW").Call(
		uintptr(key), uintptr(unsafe.Pointer(name)), 0, uintptr(kind),
		uintptr(unsafe.Pointer(&letters[0])), uintptr(len(letters)*2))
	if code != 0 {
		return syscall.Errno(code)
	}
	return nil
}
