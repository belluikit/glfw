// Command vtouchpad plugs a virtual multitouch touchpad into Linux through
// /dev/uinput (needs root) and plays a script of finger gestures on it, so
// libinput and the compositor treat it as a real laptop touchpad.
//
// Usage: vtouchpad 'pin' 'move 200 150 20' 'swipe2 300 0 30' 'wait 1500' ...
//
//	pin              one-finger strokes up and left, to put the pointer in the top-left corner
//	move dx dy n     one finger moves dx, dy (pad units, 0..1000 x 0..700) in n steps
//	swipe2 dx dy n   two fingers move together dx, dy in n steps, 16ms apart, then lift
//	pinch2 a b n     two fingers either side of the centre, a apart, move to b apart in n steps, then lift
//	pinch3 a b n     as pinch2, but a third finger lands halfway, which cancels the pinch
//	click            a finger rests on the pad and presses it
//	wait ms          pause
//
// Each step is printed with a timestamp ("vtp ...") as a positive marker.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	uiSetEvBit   = 0x40045564
	uiSetKeyBit  = 0x40045565
	uiSetAbsBit  = 0x40045567
	uiSetPropBit = 0x4004556e
	uiDevSetup   = 0x405c5503
	uiAbsSetup   = 0x401c5504
	uiDevCreate  = 0x5501
	uiDevDestroy = 0x5502

	evSyn = 0x00
	evKey = 0x01
	evAbs = 0x03

	btnLeft          = 0x110
	btnToolFinger    = 0x145
	btnTouch         = 0x14a
	btnToolDoubletap = 0x14d
	btnToolTripletap = 0x14e

	absX          = 0x00
	absY          = 0x01
	absMtSlot     = 0x2f
	absMtX        = 0x35
	absMtY        = 0x36
	absMtTracking = 0x39

	propPointer   = 0x00
	propButtonpad = 0x02

	maxX, maxY = 1000, 700
)

var (
	f     *os.File
	start = time.Now()
	track = int32(100)
)

func ioctl(req, arg uintptr) {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, arg); e != 0 {
		panic(fmt.Sprintf("ioctl %#x: %v", req, e))
	}
}

func emit(typ, code uint16, value int32) {
	var b [24]byte // struct input_event on 64-bit: timeval(16) type code value
	binary.LittleEndian.PutUint16(b[16:], typ)
	binary.LittleEndian.PutUint16(b[18:], code)
	binary.LittleEndian.PutUint32(b[20:], uint32(value))
	if _, err := f.Write(b[:]); err != nil {
		panic(err)
	}
}

func syn() { emit(evSyn, 0, 0) }

func logf(format string, a ...any) {
	fmt.Printf("vtp t=%d %s\n", time.Since(start).Milliseconds(), fmt.Sprintf(format, a...))
}

func setup() {
	var err error
	f, err = os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		panic(err)
	}
	for _, ev := range []uintptr{evSyn, evKey, evAbs} {
		ioctl(uiSetEvBit, ev)
	}
	for _, k := range []uintptr{btnLeft, btnToolFinger, btnTouch, btnToolDoubletap, btnToolTripletap} {
		ioctl(uiSetKeyBit, k)
	}
	for _, p := range []uintptr{propPointer, propButtonpad} {
		ioctl(uiSetPropBit, p)
	}
	abs := func(code uint16, max, res int32) {
		ioctl(uiSetAbsBit, uintptr(code))
		var b [28]byte // u16 code, pad, input_absinfo{value,min,max,fuzz,flat,resolution}
		binary.LittleEndian.PutUint16(b[0:], code)
		binary.LittleEndian.PutUint32(b[12:], uint32(max))
		binary.LittleEndian.PutUint32(b[24:], uint32(res))
		ioctl(uiAbsSetup, uintptr(unsafe.Pointer(&b[0])))
	}
	abs(absX, maxX, 10)
	abs(absY, maxY, 10)
	abs(absMtSlot, 4, 0)
	abs(absMtX, maxX, 10)
	abs(absMtY, maxY, 10)
	abs(absMtTracking, 65535, 0)
	var s [92]byte                             // input_id{bustype,vendor,product,version}, name[80], ff_effects_max
	binary.LittleEndian.PutUint16(s[0:], 0x03) // BUS_USB
	binary.LittleEndian.PutUint16(s[2:], 0x1234)
	binary.LittleEndian.PutUint16(s[4:], 0x5678)
	copy(s[8:], "vtouchpad")
	ioctl(uiDevSetup, uintptr(unsafe.Pointer(&s[0])))
	ioctl(uiDevCreate, 0)
	logf("created; waiting for the compositor to pick it up")
	time.Sleep(3 * time.Second)
}

// fingers puts n fingers down at (x, y), spaced 200 apart in x, moves them
// together by (dx, dy) in steps, and lifts them.
func fingers(n int, x, y, dx, dy int32, steps int) {
	tool := map[int]uint16{1: btnToolFinger, 2: btnToolDoubletap}[n]
	for i := 0; i < n; i++ {
		emit(evAbs, absMtSlot, int32(i))
		track++
		emit(evAbs, absMtTracking, track)
		emit(evAbs, absMtX, x+int32(i)*200)
		emit(evAbs, absMtY, y)
	}
	emit(evKey, btnTouch, 1)
	emit(evKey, tool, 1)
	emit(evAbs, absX, x)
	emit(evAbs, absY, y)
	syn()
	time.Sleep(16 * time.Millisecond)
	for s := 1; s <= steps; s++ {
		cx, cy := x+dx*int32(s)/int32(steps), y+dy*int32(s)/int32(steps)
		for i := 0; i < n; i++ {
			emit(evAbs, absMtSlot, int32(i))
			emit(evAbs, absMtX, cx+int32(i)*200)
			emit(evAbs, absMtY, cy)
		}
		emit(evAbs, absX, cx)
		emit(evAbs, absY, cy)
		syn()
		time.Sleep(16 * time.Millisecond)
	}
	for i := 0; i < n; i++ {
		emit(evAbs, absMtSlot, int32(i))
		emit(evAbs, absMtTracking, -1)
	}
	emit(evKey, btnTouch, 0)
	emit(evKey, tool, 0)
	syn()
	time.Sleep(50 * time.Millisecond)
}

// pinch puts two fingers down either side of the pad's centre, from pad
// units apart, moves them symmetrically to to apart in steps, and lifts them.
// With third, a third finger lands halfway through.
func pinch(from, to int32, steps int, third bool) {
	cx, cy := int32(maxX/2), int32(maxY/2)
	put := func(gap int32) {
		for i, x := range []int32{cx - gap/2, cx + gap/2} {
			emit(evAbs, absMtSlot, int32(i))
			emit(evAbs, absMtX, x)
			emit(evAbs, absMtY, cy)
		}
		emit(evAbs, absX, cx-gap/2)
		emit(evAbs, absY, cy)
	}
	for i := 0; i < 2; i++ {
		emit(evAbs, absMtSlot, int32(i))
		track++
		emit(evAbs, absMtTracking, track)
	}
	put(from)
	emit(evKey, btnTouch, 1)
	emit(evKey, btnToolDoubletap, 1)
	syn()
	time.Sleep(16 * time.Millisecond)
	fingers := 2
	for s := 1; s <= steps; s++ {
		if third && s == steps/2 {
			emit(evAbs, absMtSlot, 2)
			track++
			emit(evAbs, absMtTracking, track)
			emit(evAbs, absMtX, cx)
			emit(evAbs, absMtY, cy+150)
			emit(evKey, btnToolDoubletap, 0)
			emit(evKey, btnToolTripletap, 1)
			fingers = 3
			logf("third finger down")
		}
		put(from + (to-from)*int32(s)/int32(steps))
		syn()
		time.Sleep(16 * time.Millisecond)
	}
	for i := 0; i < fingers; i++ {
		emit(evAbs, absMtSlot, int32(i))
		emit(evAbs, absMtTracking, -1)
	}
	emit(evKey, btnTouch, 0)
	if fingers == 3 {
		emit(evKey, btnToolTripletap, 0)
	} else {
		emit(evKey, btnToolDoubletap, 0)
	}
	syn()
	time.Sleep(50 * time.Millisecond)
}

func clampStart(v, d, max int32) int32 {
	// start so that v..v+d stays on the pad, with room for a second finger in x
	s := v
	if d < 0 {
		s = v - d
	}
	if s+d > max || s > max {
		s = max / 2
	}
	return s
}

func main() {
	setup()
	defer func() { ioctl(uiDevDestroy, 0); logf("destroyed") }()
	for _, cmd := range os.Args[1:] {
		p := strings.Fields(cmd)
		n := func(i int) int32 { v, _ := strconv.Atoi(p[i]); return int32(v) }
		switch p[0] {
		case "pin":
			for i := 0; i < 6; i++ {
				fingers(1, 900, 650, -800, -600, 10)
			}
			logf("pin")
		case "move":
			fingers(1, clampStart(100, n(1), maxX-250), clampStart(100, n(2), maxY), n(1), n(2), int(n(3)))
			logf("move %d %d", n(1), n(2))
		case "swipe2":
			x := int32(300)
			if n(1) < 0 {
				x = 600
			}
			y := int32(350)
			if n(2) > 0 {
				y = 100
			} else if n(2) < 0 {
				y = 600
			}
			logf("swipe2 %d %d begin", n(1), n(2))
			fingers(2, x, y, n(1), n(2), int(n(3)))
			logf("swipe2 %d %d lifted", n(1), n(2))
		case "pinch2", "pinch3":
			logf("%s %d %d begin", p[0], n(1), n(2))
			pinch(n(1), n(2), int(n(3)), p[0] == "pinch3")
			logf("%s %d %d lifted", p[0], n(1), n(2))
		case "click":
			// a finger resting still on the pad, the pad pressed and released
			emit(evAbs, absMtSlot, 0)
			track++
			emit(evAbs, absMtTracking, track)
			emit(evAbs, absMtX, 500)
			emit(evAbs, absMtY, 350)
			emit(evKey, btnTouch, 1)
			emit(evKey, btnToolFinger, 1)
			emit(evAbs, absX, 500)
			emit(evAbs, absY, 350)
			syn()
			time.Sleep(50 * time.Millisecond)
			emit(evKey, btnLeft, 1)
			syn()
			time.Sleep(80 * time.Millisecond)
			emit(evKey, btnLeft, 0)
			syn()
			time.Sleep(50 * time.Millisecond)
			emit(evAbs, absMtTracking, -1)
			emit(evKey, btnTouch, 0)
			emit(evKey, btnToolFinger, 0)
			syn()
			time.Sleep(100 * time.Millisecond)
			logf("click")
		case "wait":
			time.Sleep(time.Duration(n(1)) * time.Millisecond)
		default:
			panic("unknown command " + cmd)
		}
	}
}
