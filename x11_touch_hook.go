//go:build (linux && !x11 && !wayland) || (linux && x11)
// +build linux,!x11,!wayland linux,x11

package glfw

//#include <X11/extensions/XI2.h>
//#define GLFW_INCLUDE_NONE
//#include "glfw/include/GLFW/glfw3.h"
//extern int _glfwTestTouchAvailableX11(void);
//extern int _glfwTestTouchSelectedX11(GLFWwindow* window);
//extern int _glfwTestInputTouchX11(GLFWwindow* window, int evtype, int touchID, double x, double y, unsigned long time);
//extern int _glfwTestRawMotionIsCopyX11(unsigned long time, double dx, double dy);
import "C"

// Bridges to the X11 touch test hooks (belluikit/bellui#1515). cgo is not
// permitted in _test.go files, so they live here; export_x11_touch_test.go
// hands them to the integration tests.

// testTouchAvailableX11 reports whether the X server speaks XInput 2.2, the
// first version with touch events.
func testTouchAvailableX11() bool {
	return C._glfwTestTouchAvailableX11() != 0
}

// testTouchSelectedX11 asks the X server what the window selected for touch:
// 1 for all three touch events, 0 for none, -1 for some or on failure.
func testTouchSelectedX11(w *Window) int {
	return int(C._glfwTestTouchSelectedX11(w.data))
}

// x11TouchEvent names an XInput 2 event type for testInputTouchX11.
type x11TouchEvent int

const (
	x11TouchBegin  x11TouchEvent = C.XI_TouchBegin
	x11TouchUpdate x11TouchEvent = C.XI_TouchUpdate
	x11TouchEnd    x11TouchEvent = C.XI_TouchEnd
	x11Motion      x11TouchEvent = C.XI_Motion
)

// testInputTouchX11 feeds one XI event to the touch path as if the server
// had sent it for w, and reports whether the path took it as touch.
func testInputTouchX11(w *Window, evtype x11TouchEvent, id int, x, y float64) bool {
	return testInputTouchAtX11(w, evtype, id, x, y, 0)
}

// testInputTouchAtX11 is testInputTouchX11 for an event with a server time, in
// milliseconds. Zero is CurrentTime: none.
func testInputTouchAtX11(w *Window, evtype x11TouchEvent, id int, x, y float64, ms uint32) bool {
	return C._glfwTestInputTouchX11(w.data, C.int(evtype), C.int(id), C.double(x), C.double(y), C.ulong(ms)) != 0
}

// testRawMotionIsCopyX11 runs one raw motion through the X11 backend's copy
// check and reports whether it was dropped as the copy of the one before.
func testRawMotionIsCopyX11(time uint64, dx, dy float64) bool {
	return C._glfwTestRawMotionIsCopyX11(C.ulong(time), C.double(dx), C.double(dy)) != 0
}
