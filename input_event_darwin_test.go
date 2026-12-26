//go:build darwin && glfwcocoatest

package glfw_test

import (
	"testing"
	"time"

	glfw "github.com/belluikit/glfw"
)

// A click says where and when it happened, not where the cursor is and what
// the time is by the time it is handled (belluikit/bellui#2081,
// belluikit/bellui#2112).
func TestCocoaClickPositionAndTime(t *testing.T) {
	w := newHiddenWindow(t)
	type click struct {
		x, y float64
		at   time.Duration
		ok   bool
	}
	var got []click
	var after bool
	do(func() {
		w.SetMouseButtonCallback(func(w *glfw.Window, _ glfw.MouseButton, _ glfw.Action, _ glfw.ModifierKey) {
			x, y := w.GetMouseButtonPos()
			at, ok := glfw.GetInputEventTime()
			got = append(got, click{x, y, at, ok})
		})
		glfw.SimulateCocoaClick(w, 30, 40, true, 100*time.Second)
		glfw.SimulateCocoaClick(w, 31, 42, false, 100*time.Second+250*time.Millisecond)
		glfw.SimulateCocoaClick(w, 5, 6, true, 0) // made up, without a time
		_, after = glfw.GetInputEventTime()
	})
	want := []click{
		{30, 40, 100 * time.Second, true},
		{31, 42, 100*time.Second + 250*time.Millisecond, true},
		{5, 6, 0, false},
	}
	if len(got) != len(want) {
		t.Fatalf("clicks: got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("click %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	if after {
		t.Error("an event time is reported outside of the callback")
	}
}

// Once a click is reported its position is forgotten, so an event without one
// does not get it.
func TestCocoaMouseButtonPosOutsideCallback(t *testing.T) {
	w := newHiddenWindow(t)
	do(func() {
		glfw.SimulateCocoaClick(w, 30, 40, true, time.Second)
		x, y := w.GetMouseButtonPos()
		cx, cy := w.GetCursorPos()
		if x != cx || y != cy {
			t.Errorf("outside of the callback: got %v,%v, want the cursor's %v,%v", x, y, cx, cy)
		}
	})
}
