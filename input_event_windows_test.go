//go:build windows

package glfw_test

import (
	"syscall"
	"testing"
	"time"
	"unsafe"

	glfw "github.com/belluikit/glfw"
)

// A press and release that waited in the message queue are reported where and
// when they were posted (belluikit/bellui#2081, belluikit/bellui#2112).
func TestWin32LateClickKeepsItsPlaceAndTime(t *testing.T) {
	const (
		wmLButtonDown = 0x0201
		wmLButtonUp   = 0x0202
	)
	postMessage := syscall.NewLazyDLL("user32.dll").NewProc("PostMessageW")

	var w *glfw.Window
	var err error
	do(func() {
		glfw.DefaultWindowHints()
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
		glfw.WindowHint(glfw.Visible, glfw.False)
		w, err = glfw.CreateWindow(320, 240, t.Name(), nil, nil)
	})
	if err != nil {
		t.Fatalf("CreateWindow: %v", err)
	}
	t.Cleanup(func() { do(w.Destroy) })

	type click struct {
		x, y float64
		at   time.Duration
		ok   bool
	}
	var got []click
	do(func() {
		glfw.PollEvents()
		w.SetMouseButtonCallback(func(w *glfw.Window, _ glfw.MouseButton, _ glfw.Action, _ glfw.ModifierKey) {
			x, y := w.GetMouseButtonPos()
			at, ok := glfw.GetInputEventTime()
			got = append(got, click{x, y, at, ok})
		})
		hwnd := uintptr(unsafe.Pointer(w.GetWin32Window()))
		post := func(msg uintptr, x, y int16) {
			postMessage.Call(hwnd, msg, 0, uintptr(uint32(uint16(y))<<16|uint32(uint16(x))))
		}
		post(wmLButtonDown, 50, 60)
		time.Sleep(500 * time.Millisecond)
		post(wmLButtonUp, -5, 61) // a drag out of the window to the left
		time.Sleep(200 * time.Millisecond)
		glfw.PollEvents()
	})

	if len(got) != 2 || !got[0].ok || !got[1].ok {
		t.Fatalf("clicks: %+v, want two with a time", got)
	}
	if got[0].x != 50 || got[0].y != 60 || got[1].x != -5 || got[1].y != 61 {
		t.Errorf("positions: %+v, want 50,60 and -5,61", got)
	}
	if held := got[1].at - got[0].at; held < 450*time.Millisecond || held > 3*time.Second {
		t.Errorf("held for %v, want about 500ms", held)
	}
}
