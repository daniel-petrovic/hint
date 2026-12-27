//go:build linux || darwin || freebsd || openbsd || netbsd

package ui

import (
	"syscall"
	"unsafe"
)

type termios struct {
	Iflag  uint32
	Oflag  uint32
	Cflag  uint32
	Lflag  uint32
	Line   uint8
	Cc     [32]uint8
	Ispeed uint32
	Ospeed uint32
}

const (
	// Linux values
	linuxICRNL  = 0x00000100
	linuxIXON   = 0x00000400
	linuxOPOST  = 0x00000001
	linuxECHO   = 0x00000008
	linuxICANON = 0x00000002
	linuxISIG   = 0x00000001
	linuxIEXTEN = 0x00008000
	linuxCS8    = 0x00000030
	linuxVMIN   = 6
	linuxVTIME  = 5
)

func makeRaw(fd int) (*termios, error) {
	old, err := getTermios(fd)
	if err != nil {
		return nil, err
	}
	raw := *old
	raw.Iflag &^= (linuxICRNL | linuxIXON)
	raw.Oflag &^= (linuxOPOST)
	raw.Lflag &^= (linuxECHO | linuxICANON | linuxISIG | linuxIEXTEN)
	raw.Cflag &^= (uint32(0x00000030)) // CSIZE
	raw.Cflag |= linuxCS8
	raw.Cc[linuxVMIN] = 1
	raw.Cc[linuxVTIME] = 0
	if err := setTermios(fd, &raw); err != nil {
		return nil, err
	}
	return old, nil
}

func restore(fd int, t *termios) {
	if t != nil {
		_ = setTermios(fd, t)
	}
}

func getTermios(fd int) (*termios, error) {
	t := &termios{}
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), uintptr(ioctlRead()), uintptr(unsafe.Pointer(t)), 0, 0, 0)
	if errno != 0 {
		return nil, errno
	}
	return t, nil
}

func setTermios(fd int, t *termios) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), uintptr(ioctlWrite()), uintptr(unsafe.Pointer(t)), 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func ioctlRead() uintptr {
	// Linux TCGETS
	return 0x5401
}

func ioctlWrite() uintptr {
	// Linux TCSETS
	return 0x5402
}

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func termWidth(fd int) int {
	w := &winsize{}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(0x5413), uintptr(unsafe.Pointer(w)))
	if errno != 0 || w.Col == 0 {
		return 80
	}
	return int(w.Col)
}

func termHeight(fd int) int {
	w := &winsize{}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(0x5413), uintptr(unsafe.Pointer(w)))
	if errno != 0 || w.Row == 0 {
		return 24
	}
	return int(w.Row)
}
