//go:build glfwintegration && ((linux && !x11 && !wayland) || (linux && x11))

package glfw_test

import (
	"os"
	"testing"

	glfw "github.com/belluikit/glfw"
)

// newX11TouchWindow skips unless the backend is X11 on an XInput 2.2 server,
// and returns a hidden window.
func newX11TouchWindow(t *testing.T) *glfw.Window {
	t.Helper()
	var x11, touch bool
	do(func() {
		x11 = glfw.GetPlatform() == glfw.PlatformX11
		if x11 {
			touch = glfw.TestTouchAvailableX11()
		}
	})
	if !x11 {
		t.Skip("X11-only")
	}
	if !touch {
		// run-integration.sh sets this for its own Xvfb, which speaks XInput
		// 2.2 and later: there a skip would hide GLFW no longer asking for it.
		if os.Getenv("GLFW_TEST_REQUIRE_X11_TOUCH") != "" {
			t.Fatal("GLFW reports no XInput 2.2 touch on a server that has it")
		}
		t.Skip("the X server is older than XInput 2.2")
	}
	return newHiddenWindow(t)
}

// X11 (belluikit/bellui#1515): setting a touch callback selects the window's
// touch events on the server, and removing it deselects them. The server is
// asked what the window selected, so this checks the server's state and not
// a flag of GLFW's own.
func TestX11TouchCallbackSelectsTouchEvents(t *testing.T) {
	w := newX11TouchWindow(t)

	selected := func() (s int) {
		do(func() { s = glfw.TestTouchSelectedX11(w) })
		return s
	}
	if s := selected(); s != 0 {
		t.Fatalf("before any touch callback: selected = %d, want 0", s)
	}

	cb := func(*glfw.Window, int, glfw.TouchPhase, float64, float64) {}
	do(func() { w.SetTouchCallback(cb) })
	if s := selected(); s != 1 {
		t.Fatalf("with a touch callback: selected = %d, want 1 (all three touch events)", s)
	}

	// Replacing one callback with another changes nothing on the server.
	do(func() { w.SetTouchCallback(cb) })
	if s := selected(); s != 1 {
		t.Fatalf("after replacing the callback: selected = %d, want 1", s)
	}

	do(func() { w.SetTouchCallback(nil) })
	if s := selected(); s != 0 {
		t.Fatalf("after removing the callback: selected = %d, want 0", s)
	}
}

// X11 (belluikit/bellui#1515): the touch path turns XI_TouchBegin, Update and
// End into the three touch phases with the touch id and the window-relative
// position, and leaves other XInput 2 events to the rest of GLFW.
func TestX11TouchEventsReachTheCallback(t *testing.T) {
	w := newX11TouchWindow(t)

	type touch struct {
		id    int
		phase glfw.TouchPhase
		x, y  float64
	}
	var got []touch
	do(func() {
		w.SetTouchCallback(func(_ *glfw.Window, id int, p glfw.TouchPhase, x, y float64) {
			got = append(got, touch{id, p, x, y})
		})
	})

	var took []bool
	do(func() {
		took = []bool{
			glfw.TestInputTouchX11(w, glfw.X11TouchBegin, 7, 10.5, 20.25),
			glfw.TestInputTouchX11(w, glfw.X11TouchUpdate, 7, 30, 40),
			glfw.TestInputTouchX11(w, glfw.X11TouchBegin, 8, 100, 110),
			glfw.TestInputTouchX11(w, glfw.X11TouchEnd, 7, 31, 41),
			glfw.TestInputTouchX11(w, glfw.X11TouchEnd, 8, 101, 111),
			glfw.TestInputTouchX11(w, glfw.X11Motion, 0, 5, 5),
		}
	})

	wantTook := []bool{true, true, true, true, true, false}
	for i := range wantTook {
		if took[i] != wantTook[i] {
			t.Errorf("event %d: taken as touch = %v, want %v", i, took[i], wantTook[i])
		}
	}

	want := []touch{
		{7, glfw.TouchBegin, 10.5, 20.25},
		{7, glfw.TouchMove, 30, 40},
		{8, glfw.TouchBegin, 100, 110},
		{7, glfw.TouchEnd, 31, 41},
		{8, glfw.TouchEnd, 101, 111},
	}
	if len(got) != len(want) {
		t.Fatalf("callback got %d events %v, want %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
