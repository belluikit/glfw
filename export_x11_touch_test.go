//go:build glfwintegration && ((linux && !x11 && !wayland) || (linux && x11))

package glfw

// The X11 touch test hooks, for the glfw_test integration tests
// (belluikit/bellui#1515).
var (
	TestTouchAvailableX11  = testTouchAvailableX11
	TestTouchSelectedX11   = testTouchSelectedX11
	TestInputTouchX11      = testInputTouchX11
	TestInputTouchAtX11    = testInputTouchAtX11
	TestRawMotionIsCopyX11 = testRawMotionIsCopyX11
)

type X11TouchEvent = x11TouchEvent

const (
	X11TouchBegin  = x11TouchBegin
	X11TouchUpdate = x11TouchUpdate
	X11TouchEnd    = x11TouchEnd
	X11Motion      = x11Motion
)
