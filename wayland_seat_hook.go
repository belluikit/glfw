//go:build (linux && !x11 && !wayland) || (linux && wayland)
// +build linux,!x11,!wayland linux,wayland

package glfw

//extern int _glfwTestSeatVersionWayland(void);
import "C"

// testSeatVersionWayland reports the version GLFW bound the Wayland seat at,
// 0 without a seat, for the belluikit/glfw#17 integration test. cgo is not
// permitted in _test.go files, so the bridge lives here.
func testSeatVersionWayland() int {
	return int(C._glfwTestSeatVersionWayland())
}
