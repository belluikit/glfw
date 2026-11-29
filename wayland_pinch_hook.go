//go:build (linux && !x11 && !wayland) || (linux && wayland)
// +build linux,!x11,!wayland linux,wayland

package glfw

//#define GLFW_INCLUDE_NONE
//#include "glfw/include/GLFW/glfw3.h"
//extern void _glfwTestPinchWayland(GLFWwindow* window, int event, double scale, int cancelled, int decoration);
//extern int _glfwTestPinchStateWayland(void);
import "C"

// Bridges to the Wayland pinch test hooks (belluikit/glfw#14). cgo is not
// permitted in _test.go files, so they live here; export_wayland_pinch_test.go
// hands them to the integration tests.

// waylandPinchEvent names a zwp_pointer_gesture_pinch_v1 event for
// testPinchWayland.
type waylandPinchEvent int

const (
	waylandPinchBegin waylandPinchEvent = iota
	waylandPinchUpdate
	waylandPinchEnd
)

// testPinchWayland feeds one pinch event to the Wayland backend as if the
// compositor had sent it. A begin is over w's content, or with decoration
// over another surface of w. An update carries the scale since the start of
// the pinch, as the protocol does.
func testPinchWayland(w *Window, event waylandPinchEvent, scale float64, cancelled, decoration bool) {
	C._glfwTestPinchWayland(w.data, C.int(event), C.double(scale), cInt(cancelled), cInt(decoration))
}

// testPinchStateWayland reports whether the backend bound the gestures
// global, made the pointer's pinch gesture, and has a pinch in progress over
// a window.
func testPinchStateWayland() (manager, pinch, inProgress bool) {
	v := C._glfwTestPinchStateWayland()
	return v&1 != 0, v&2 != 0, v&4 != 0
}

func cInt(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
