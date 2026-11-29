// Command vwheel plugs a virtual high-resolution wheel mouse into Linux
// through /dev/uinput (needs root) and turns its wheel in phases given as
// arguments:
//
//	"full N"     N whole notches up, the control
//	"quarter N"  N quarter notches down (REL_WHEEL_HI_RES 30; a notch is 120)
//	"half N"     N half notches down (REL_WHEEL_HI_RES 60)
//
// REL_WHEEL comes with each whole notch, as a real high-resolution wheel
// reports. The opposite signs let a log tell the phases apart.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const (
	uiSetEvBit   = 0x40045564
	uiSetKeyBit  = 0x40045565
	uiSetRelBit  = 0x40045566
	uiDevSetup   = 0x405c5503
	uiDevCreate  = 0x5501
	uiDevDestroy = 0x5502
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

func main() {
	var err error
	if f, err = os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0); err != nil {
		panic(err)
	}
	ioctl(uiSetEvBit, 0)
	ioctl(uiSetEvBit, 1)
	ioctl(uiSetEvBit, 2)
	ioctl(uiSetKeyBit, 0x110)
	for _, r := range []uintptr{0x00, 0x01, 0x08, 0x0b} { // REL_X, REL_Y, REL_WHEEL, REL_WHEEL_HI_RES
		ioctl(uiSetRelBit, r)
	}
	var s [92]byte
	binary.LittleEndian.PutUint16(s[0:], 0x03)
	binary.LittleEndian.PutUint16(s[2:], 0x1234)
	binary.LittleEndian.PutUint16(s[4:], 0x5679)
	copy(s[8:], "vwheel")
	ioctl(uiDevSetup, uintptr(unsafe.Pointer(&s[0])))
	ioctl(uiDevCreate, 0)
	defer ioctl(uiDevDestroy, 0)
	time.Sleep(3 * time.Second)
	emit(2, 0x00, 5) // a small pointer move first
	emit(0, 0, 0)
	time.Sleep(300 * time.Millisecond)
	// Each argument is a phase: "full N" scrolls up N whole notches (the
	// control), "quarter N" / "half N" scroll down N steps of a quarter or
	// half notch, with REL_WHEEL on each whole notch, as a real wheel does.
	for _, phase := range os.Args[1:] {
		var kind string
		var n int
		fmt.Sscan(phase, &kind, &n)
		step, per := int32(-120), 1
		switch kind {
		case "quarter":
			step, per = 30, 4
		case "half":
			step, per = 60, 2
		}
		for i := 1; i <= n; i++ {
			emit(2, 0x0b, step)
			if i%per == 0 {
				if step < 0 {
					emit(2, 0x08, -1)
				} else {
					emit(2, 0x08, 1)
				}
			}
			emit(0, 0, 0)
			time.Sleep(60 * time.Millisecond)
		}
		fmt.Printf("vwheel phase %q done\n", phase)
		time.Sleep(500 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
}
