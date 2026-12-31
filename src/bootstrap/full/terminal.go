package full

import (
	"os"
	"syscall"
	"unsafe"
)

// istTerminal fragt den Kernel nach den Terminaleinstellungen der Datei. Andere zeichenweise
// Geräte wie /dev/null haben keine.
func istTerminal(datei *os.File) bool {
	var einstellungen syscall.Termios

	_, _, fehler := syscall.Syscall(syscall.SYS_IOCTL, datei.Fd(), syscall.TCGETS,
		uintptr(unsafe.Pointer(&einstellungen)))

	return fehler == 0
}
