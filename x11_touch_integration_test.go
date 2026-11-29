//go:build glfwintegration && ((linux && !x11 && !wayland) || (linux && x11))

package glfw_test

import (
	"os"
	"os/exec"
	"testing"
	"time"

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

// X11: raw mouse motion still reaches a window in disabled-cursor mode. The
// touch change (belluikit/bellui#1515) rewrote the handler both share, which
// fetches an XInput 2 event's data once for either. XTest motion, sent with
// xdotool, comes from the XTEST pointer, which the server reports as raw
// motion too.
func TestX11RawMouseMotionStillArrives(t *testing.T) {
	var x11 bool
	do(func() { x11 = glfw.GetPlatform() == glfw.PlatformX11 })
	if !x11 {
		t.Skip("X11-only")
	}
	xdotool, err := exec.LookPath("xdotool")
	if err != nil {
		if os.Getenv("GLFW_TEST_REQUIRE_X11_TOUCH") != "" {
			t.Fatal("no xdotool on the harness's Xvfb, where this test must run")
		}
		t.Skip("no xdotool")
	}

	var w *glfw.Window
	do(func() {
		glfw.DefaultWindowHints()
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
		glfw.WindowHint(glfw.Visible, glfw.True)
		w, err = glfw.CreateWindow(320, 240, t.Name(), nil, nil)
	})
	if err != nil {
		t.Fatalf("CreateWindow: %v", err)
	}
	t.Cleanup(func() { do(w.Destroy) })

	var supported, focused bool
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		do(func() {
			w.Focus()
			glfw.PollEvents()
			focused = w.GetAttrib(glfw.Focused) == glfw.True
		})
		if focused {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !focused {
		t.Fatal("the window never got the focus disabled-cursor mode needs")
	}

	var moves [][2]float64
	do(func() {
		supported = glfw.RawMouseMotionSupported()
		if !supported {
			return
		}
		w.SetCursorPosCallback(func(_ *glfw.Window, x, y float64) {
			moves = append(moves, [2]float64{x, y})
		})
		w.SetInputMode(glfw.CursorMode, glfw.CursorDisabled)
		w.SetInputMode(glfw.RawMouseMotion, glfw.True)
		glfw.PollEvents()
	})
	if !supported {
		t.Fatal("raw mouse motion unsupported on a server with XInput 2")
	}

	var startX, startY float64
	do(func() {
		glfw.PollEvents()
		moves = nil
		startX, startY = w.GetCursorPos()
	})

	if out, err := exec.Command(xdotool, "mousemove_relative", "--", "37", "-23").CombinedOutput(); err != nil {
		t.Fatalf("xdotool: %v: %s", err, out)
	}

	var x, y float64
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		do(func() {
			glfw.PollEvents()
			x, y = w.GetCursorPos()
		})
		if x != startX || y != startY {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Raw motion is the device's own delta, with no acceleration applied.
	if x-startX != 37 || y-startY != -23 {
		t.Fatalf("virtual cursor moved by (%v, %v) after a raw (37, -23); moves %v", x-startX, y-startY, moves)
	}
}

// X11: the raw-motion copy check drops a motion that repeats the one before
// it in time and deltas, once. Two real motions alike in both, each followed
// by its copy, both count (belluikit/bellui#1515).
func TestX11RawMotionCopyIsDroppedOnce(t *testing.T) {
	var x11 bool
	do(func() { x11 = glfw.GetPlatform() == glfw.PlatformX11 })
	if !x11 {
		t.Skip("X11-only")
	}

	steps := []struct {
		time   uint64
		dx, dy float64
		copy   bool
	}{
		{1000, 3, -2, false}, // a motion
		{1000, 3, -2, true},  // its copy
		{1000, 3, -2, false}, // a second motion, alike in time and deltas
		{1000, 3, -2, true},  // its copy
		{1000, 3, -1, false}, // same time, other deltas
		{1000, 3, -4, false}, // same time and dx as the motion before, other dy
		{1000, 5, -4, false}, // same time and dy as the motion before, other dx
		{1001, 5, -4, false}, // same deltas, later
		{1001, 5, -4, true},  // its copy
	}
	for i, s := range steps {
		var got bool
		do(func() { got = glfw.TestRawMotionIsCopyX11(s.time, s.dx, s.dy) })
		if got != s.copy {
			t.Errorf("step %d (%d, %v, %v): dropped as a copy = %v, want %v", i, s.time, s.dx, s.dy, got, s.copy)
		}
	}
}
