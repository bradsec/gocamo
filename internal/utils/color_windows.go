package utils

import (
	"os"
	"syscall"
)

// enableColor turns on ANSI sequences, which older Windows consoles print as text by default.
func enableColor() bool {
	const virtualTerminal = 0x4
	h := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		return false
	}
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode").Call(uintptr(h), uintptr(mode|virtualTerminal))
	return ok != 0
}
