//go:build glfwintegration && ((linux && !x11 && !wayland) || (linux && wayland))

package glfw

// The Wayland seat hook, for the glfw_test integration tests
// (belluikit/glfw#17).
var TestSeatVersionWayland = testSeatVersionWayland
