//go:build glfwintegration && ((linux && !x11 && !wayland) || (linux && x11))

// The file name puts these after integration_test.go: TestStartWaylandDragGuard
// needs a process that has seen no button press.

package glfw_test

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	glfw "github.com/belluikit/glfw"
)

// lateClick is what a mouse button callback can learn about its event.
type lateClick struct {
	action     glfw.Action
	x, y       float64 // of the event
	nowX, nowY float64 // of the cursor, when the callback ran
	at         time.Duration
	timed      bool
}

func recordClicks(w *glfw.Window, got *[]lateClick) {
	w.SetMouseButtonCallback(func(w *glfw.Window, _ glfw.MouseButton, a glfw.Action, _ glfw.ModifierKey) {
		c := lateClick{action: a}
		c.x, c.y = w.GetMouseButtonPos()
		c.nowX, c.nowY = w.GetCursorPos()
		c.at, c.timed = glfw.GetInputEventTime()
		*got = append(*got, c)
	})
}

// X11: two clicks that waited for a busy application, handled after the cursor
// moved on, are reported where and when they happened
// (belluikit/bellui#2081, belluikit/bellui#2112).
func TestX11LateClicksKeepTheirPlaceAndTime(t *testing.T) {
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
	pump(20)

	var got []lateClick
	var id string
	do(func() {
		recordClicks(w, &got)
		id = fmt.Sprint(uint64(w.GetX11Window()))
	})
	// Nothing is polled while this runs, as in a busy application.
	if out, err := exec.Command(xdotool, "mousemove", "--window", id, "50", "60", "sleep", "0.1",
		"click", "1", "sleep", "0.5", "click", "1", "sleep", "0.1", "mousemove", "--window", id, "200", "150").CombinedOutput(); err != nil {
		t.Fatalf("xdotool: %v: %s", err, out)
	}
	pump(20)

	if len(got) != 4 {
		t.Fatalf("got %d button events, want 4: %+v", len(got), got)
	}
	for i, c := range got {
		if c.x != 50 || c.y != 60 {
			t.Errorf("event %d at %v,%v, want 50,60", i, c.x, c.y)
		}
		if c.nowX != 200 || c.nowY != 150 {
			t.Errorf("event %d: the cursor is at %v,%v, want 200,150: the click was not late", i, c.nowX, c.nowY)
		}
		if !c.timed {
			t.Errorf("event %d has no time", i)
		}
	}
	if apart := got[2].at - got[0].at; apart < 450*time.Millisecond || apart > 3*time.Second {
		t.Errorf("the presses are %v apart, want about 500ms", apart)
	}
}

// Wayland: a press and release that waited for a busy application are reported
// where and when they happened.
func TestWaylandLateClickKeepsItsPlaceAndTime(t *testing.T) {
	var wayland bool
	do(func() { wayland = glfw.GetPlatform() == glfw.PlatformWayland })
	if !wayland {
		t.Skip("Wayland-only")
	}
	injector := os.Getenv("GLFW_TEST_VPTR_INJECT")
	if injector == "" {
		t.Skip("no GLFW_TEST_VPTR_INJECT injector (needs zwlr_virtual_pointer, e.g. sway)")
	}

	var w *glfw.Window
	var err error
	do(func() {
		glfw.DefaultWindowHints()
		glfw.WindowHint(glfw.Visible, glfw.True)
		w, err = glfw.CreateWindow(800, 600, t.Name(), nil, nil)
	})
	if err != nil {
		t.Fatalf("CreateWindow: %v", err)
	}
	t.Cleanup(func() { do(w.Destroy) })

	var got []lateClick
	entered := false
	do(func() {
		w.MakeContextCurrent()
		recordClicks(w, &got)
		w.SetCursorEnterCallback(func(_ *glfw.Window, in bool) { entered = entered || in })
		w.SwapBuffers()
		for i := 0; i < 10; i++ {
			glfw.WaitEventsTimeout(0.05)
			w.SwapBuffers()
		}
		entered = false
	})

	inj := exec.Command(injector, "click")
	inj.Env = os.Environ()
	if err := inj.Start(); err != nil {
		t.Skipf("cannot start injector: %v", err)
	}
	var pressX, pressY, endX, endY float64
	do(func() {
		// The injector moves over the window, waits 400 ms, and presses.
		for deadline := time.Now().Add(3 * time.Second); !entered && time.Now().Before(deadline); {
			glfw.WaitEventsTimeout(0.02)
		}
		pressX, pressY = w.GetCursorPos()
	})
	if err := inj.Wait(); err != nil { // busy until it has clicked and moved away
		t.Fatalf("injector: %v", err)
	}
	pump(20)
	do(func() { endX, endY = w.GetCursorPos() })

	if !entered {
		t.Skip("virtual-pointer injection did not reach the window")
	}
	if len(got) != 2 || got[0].action != glfw.Press || got[1].action != glfw.Release {
		t.Fatalf("button events: %+v, want a press and a release", got)
	}
	if pressX == endX && pressY == endY {
		t.Fatalf("the cursor never moved away from %v,%v", pressX, pressY)
	}
	for i, c := range got {
		if c.x != pressX || c.y != pressY {
			t.Errorf("event %d at %v,%v, want %v,%v", i, c.x, c.y, pressX, pressY)
		}
		if !c.timed {
			t.Errorf("event %d has no time", i)
		}
	}
	if held := got[1].at - got[0].at; held < 450*time.Millisecond || held > 3*time.Second {
		t.Errorf("held for %v, want about 500ms", held)
	}
}

// Touches carry their time too. The server's clock is 32 bits of milliseconds;
// the times go on across its start-over, and an event without one says so.
func TestX11TouchTimes(t *testing.T) {
	w := newX11TouchWindow(t)
	var got []time.Duration
	var timed []bool
	do(func() {
		w.SetTouchCallback(func(*glfw.Window, int, glfw.TouchPhase, float64, float64) {
			at, ok := glfw.GetInputEventTime()
			got, timed = append(got, at), append(timed, ok)
		})
		glfw.TestInputTouchAtX11(w, glfw.X11TouchBegin, 7, 1, 1, 0xFFFFFF00)
		glfw.TestInputTouchAtX11(w, glfw.X11TouchUpdate, 7, 2, 2, 0x00000100)
		glfw.TestInputTouchAtX11(w, glfw.X11TouchEnd, 7, 2, 2, 0)
	})
	if len(got) != 3 || !timed[0] || !timed[1] || timed[2] {
		t.Fatalf("times %v, has a time %v; want three events, the last without one", got, timed)
	}
	if d := (got[1] - got[0]).Round(time.Millisecond); d != 512*time.Millisecond {
		t.Errorf("%v apart across the clock's start-over, want 512ms", d)
	}
}
