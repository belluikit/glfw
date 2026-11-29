// Command vkey plugs a virtual uinput keyboard into Linux and types the keys
// given as arguments (a-z), one press and release each.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var f *os.File

func ioctl(req, arg uintptr) {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, arg); e != 0 {
		panic(fmt.Sprintf("ioctl %#x: %v", req, e))
	}
}

func emit(typ, code uint16, v int32) {
	var b [24]byte
	binary.LittleEndian.PutUint16(b[16:], typ)
	binary.LittleEndian.PutUint16(b[18:], code)
	binary.LittleEndian.PutUint32(b[20:], uint32(v))
	if _, err := f.Write(b[:]); err != nil {
		panic(err)
	}
}

// Linux key codes for a..z
var codes = map[rune]uint16{'q': 16, 'w': 17, 'e': 18, 'r': 19, 't': 20, 'y': 21, 'u': 22, 'i': 23, 'o': 24, 'p': 25,
	'a': 30, 's': 31, 'd': 32, 'f': 33, 'g': 34, 'h': 35, 'j': 36, 'k': 37, 'l': 38,
	'z': 44, 'x': 45, 'c': 46, 'v': 47, 'b': 48, 'n': 49, 'm': 50}

func main() {
	var err error
	if f, err = os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0); err != nil {
		panic(err)
	}
	ioctl(0x40045564, 0) // EV_SYN
	ioctl(0x40045564, 1) // EV_KEY
	for _, c := range codes {
		ioctl(0x40045565, uintptr(c))
	}
	var s [92]byte
	binary.LittleEndian.PutUint16(s[0:], 0x03)
	binary.LittleEndian.PutUint16(s[2:], 0x1234)
	binary.LittleEndian.PutUint16(s[4:], 0x567a)
	copy(s[8:], "vkey")
	ioctl(0x405c5503, uintptr(unsafe.Pointer(&s[0])))
	ioctl(0x5501, 0)
	defer ioctl(0x5502, 0)
	time.Sleep(3 * time.Second)
	for _, w := range os.Args[1:] {
		for _, r := range w {
			emit(1, codes[r], 1)
			emit(0, 0, 0)
			time.Sleep(30 * time.Millisecond)
			emit(1, codes[r], 0)
			emit(0, 0, 0)
			time.Sleep(60 * time.Millisecond)
		}
		fmt.Printf("vkey typed %q\n", w)
	}
	time.Sleep(300 * time.Millisecond)
}
