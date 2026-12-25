//go:build !windows

package main

import "errors"

// change_path only works on Windows. Elsewhere install.sh links geer into ~/.local/bin.
func change_path(dir string, add bool) error {
	return errors.New(say("only Windows keeps it where I can reach it. Add this folder in your shell's settings: ",
		"ona sadece Windows'ta ulaşabiliyorum. Şu klasörü kabuğunun ayarlarına ekle: ") + dir)
}
