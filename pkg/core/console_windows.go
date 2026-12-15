//go:build windows

package core

import (
"syscall"
"unsafe"
)

const enableVirtualTerminalProcessing = 0x0004

// EnableVirtualTerminal habilita el procesamiento de secuencias ANSI en la consola de Windows
func EnableVirtualTerminal() {
procGetConsoleMode := kernel32.NewProc("GetConsoleMode")
procSetConsoleMode := kernel32.NewProc("SetConsoleMode")

for _, stdHandle := range []syscall.Handle{syscall.Stdout, syscall.Stderr} {
var mode uint32
r, _, _ := procGetConsoleMode.Call(uintptr(stdHandle), uintptr(unsafe.Pointer(&mode)))
if r != 0 {
mode |= enableVirtualTerminalProcessing
_, _, _ = procSetConsoleMode.Call(uintptr(stdHandle), uintptr(mode))
}
}
}
