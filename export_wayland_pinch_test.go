//go:build glfwintegration && ((linux && !x11 && !wayland) || (linux && wayland))

package glfw

// The Wayland pinch hooks, for the glfw_test integration tests
// (belluikit/glfw#14).
var (
	TestPinchWayland      = testPinchWayland
	TestPinchStateWayland = testPinchStateWayland
)

type WaylandPinchEvent = waylandPinchEvent

const (
	WaylandPinchBegin  = waylandPinchBegin
	WaylandPinchUpdate = waylandPinchUpdate
	WaylandPinchEnd    = waylandPinchEnd
)
