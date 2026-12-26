package glfw

//#include <stdlib.h>
//#define GLFW_INCLUDE_NONE
//#include "glfw/include/GLFW/glfw3.h"
//void glfwSetJoystickCallbackCB();
//void glfwSetKeyCallbackCB(GLFWwindow *window);
//void glfwSetCharCallbackCB(GLFWwindow *window);
//void glfwSetCharModsCallbackCB(GLFWwindow *window);
//void glfwSetMouseButtonCallbackCB(GLFWwindow *window);
//void glfwSetCursorPosCallbackCB(GLFWwindow *window);
//void glfwSetCursorEnterCallbackCB(GLFWwindow *window);
//void glfwSetScrollCallbackCB(GLFWwindow *window);
//void glfwSetDropCallbackCB(GLFWwindow *window);
//void glfwSetDragCallbackCB(GLFWwindow *window);
//void glfwSetTouchCallbackCB(GLFWwindow *window);
//void glfwSetScrollExCallbackCB(GLFWwindow *window);
//void glfwSetPinchCallbackCB(GLFWwindow *window);
//void glfwSetPreeditCallbackCB(GLFWwindow *window);
//void glfwSetIMEStatusCallbackCB(GLFWwindow *window);
//float GetAxisAtIndex(float *axis, int i);
//unsigned char GetButtonsAtIndex(unsigned char *buttons, int i);
//float GetGamepadAxisAtIndex(GLFWgamepadstate *gp, int i);
//unsigned char GetGamepadButtonAtIndex(GLFWgamepadstate *gp, int i);
import "C"

import (
	"image"
	"time"
	"unsafe"
)

// Joystick corresponds to a joystick.
type Joystick int

// Joystick IDs.
const (
	Joystick1    Joystick = C.GLFW_JOYSTICK_1
	Joystick2    Joystick = C.GLFW_JOYSTICK_2
	Joystick3    Joystick = C.GLFW_JOYSTICK_3
	Joystick4    Joystick = C.GLFW_JOYSTICK_4
	Joystick5    Joystick = C.GLFW_JOYSTICK_5
	Joystick6    Joystick = C.GLFW_JOYSTICK_6
	Joystick7    Joystick = C.GLFW_JOYSTICK_7
	Joystick8    Joystick = C.GLFW_JOYSTICK_8
	Joystick9    Joystick = C.GLFW_JOYSTICK_9
	Joystick10   Joystick = C.GLFW_JOYSTICK_10
	Joystick11   Joystick = C.GLFW_JOYSTICK_11
	Joystick12   Joystick = C.GLFW_JOYSTICK_12
	Joystick13   Joystick = C.GLFW_JOYSTICK_13
	Joystick14   Joystick = C.GLFW_JOYSTICK_14
	Joystick15   Joystick = C.GLFW_JOYSTICK_15
	Joystick16   Joystick = C.GLFW_JOYSTICK_16
	JoystickLast Joystick = C.GLFW_JOYSTICK_LAST
)

// JoystickHatState corresponds to joystick hat states.
type JoystickHatState int

// Joystick Hat State IDs.
const (
	HatCentered  JoystickHatState = C.GLFW_HAT_CENTERED
	HatUp        JoystickHatState = C.GLFW_HAT_UP
	HatRight     JoystickHatState = C.GLFW_HAT_RIGHT
	HatDown      JoystickHatState = C.GLFW_HAT_DOWN
	HatLeft      JoystickHatState = C.GLFW_HAT_LEFT
	HatRightUp   JoystickHatState = C.GLFW_HAT_RIGHT_UP
	HatRightDown JoystickHatState = C.GLFW_HAT_RIGHT_DOWN
	HatLeftUp    JoystickHatState = C.GLFW_HAT_LEFT_UP
	HatLeftDown  JoystickHatState = C.GLFW_HAT_LEFT_DOWN
)

// GamepadAxis corresponds to a gamepad axis.
type GamepadAxis int

// Gamepad axis IDs.
const (
	AxisLeftX        GamepadAxis = C.GLFW_GAMEPAD_AXIS_LEFT_X
	AxisLeftY        GamepadAxis = C.GLFW_GAMEPAD_AXIS_LEFT_Y
	AxisRightX       GamepadAxis = C.GLFW_GAMEPAD_AXIS_RIGHT_X
	AxisRightY       GamepadAxis = C.GLFW_GAMEPAD_AXIS_RIGHT_Y
	AxisLeftTrigger  GamepadAxis = C.GLFW_GAMEPAD_AXIS_LEFT_TRIGGER
	AxisRightTrigger GamepadAxis = C.GLFW_GAMEPAD_AXIS_RIGHT_TRIGGER
	AxisLast         GamepadAxis = C.GLFW_GAMEPAD_AXIS_LAST
)

// GamepadButton corresponds to a gamepad button.
type GamepadButton int

// Gamepad button IDs.
const (
	ButtonA           GamepadButton = C.GLFW_GAMEPAD_BUTTON_A
	ButtonB           GamepadButton = C.GLFW_GAMEPAD_BUTTON_B
	ButtonX           GamepadButton = C.GLFW_GAMEPAD_BUTTON_X
	ButtonY           GamepadButton = C.GLFW_GAMEPAD_BUTTON_Y
	ButtonLeftBumper  GamepadButton = C.GLFW_GAMEPAD_BUTTON_LEFT_BUMPER
	ButtonRightBumper GamepadButton = C.GLFW_GAMEPAD_BUTTON_RIGHT_BUMPER
	ButtonBack        GamepadButton = C.GLFW_GAMEPAD_BUTTON_BACK
	ButtonStart       GamepadButton = C.GLFW_GAMEPAD_BUTTON_START
	ButtonGuide       GamepadButton = C.GLFW_GAMEPAD_BUTTON_GUIDE
	ButtonLeftThumb   GamepadButton = C.GLFW_GAMEPAD_BUTTON_LEFT_THUMB
	ButtonRightThumb  GamepadButton = C.GLFW_GAMEPAD_BUTTON_RIGHT_THUMB
	ButtonDpadUp      GamepadButton = C.GLFW_GAMEPAD_BUTTON_DPAD_UP
	ButtonDpadRight   GamepadButton = C.GLFW_GAMEPAD_BUTTON_DPAD_RIGHT
	ButtonDpadDown    GamepadButton = C.GLFW_GAMEPAD_BUTTON_DPAD_DOWN
	ButtonDpadLeft    GamepadButton = C.GLFW_GAMEPAD_BUTTON_DPAD_LEFT
	ButtonLast        GamepadButton = C.GLFW_GAMEPAD_BUTTON_LAST
	ButtonCross       GamepadButton = C.GLFW_GAMEPAD_BUTTON_CROSS
	ButtonCircle      GamepadButton = C.GLFW_GAMEPAD_BUTTON_CIRCLE
	ButtonSquare      GamepadButton = C.GLFW_GAMEPAD_BUTTON_SQUARE
	ButtonTriangle    GamepadButton = C.GLFW_GAMEPAD_BUTTON_TRIANGLE
)

// GamepadState describes the input state of a gamepad.
type GamepadState struct {
	Buttons [15]Action
	Axes    [6]float32
}

// Key corresponds to a keyboard key.
type Key int

// These key codes are inspired by the USB HID Usage Tables v1.12 (p. 53-60),
// but re-arranged to map to 7-bit ASCII for printable keys (function keys are
// put in the 256+ range).
const (
	KeyUnknown      Key = C.GLFW_KEY_UNKNOWN
	KeySpace        Key = C.GLFW_KEY_SPACE
	KeyApostrophe   Key = C.GLFW_KEY_APOSTROPHE
	KeyComma        Key = C.GLFW_KEY_COMMA
	KeyMinus        Key = C.GLFW_KEY_MINUS
	KeyPeriod       Key = C.GLFW_KEY_PERIOD
	KeySlash        Key = C.GLFW_KEY_SLASH
	Key0            Key = C.GLFW_KEY_0
	Key1            Key = C.GLFW_KEY_1
	Key2            Key = C.GLFW_KEY_2
	Key3            Key = C.GLFW_KEY_3
	Key4            Key = C.GLFW_KEY_4
	Key5            Key = C.GLFW_KEY_5
	Key6            Key = C.GLFW_KEY_6
	Key7            Key = C.GLFW_KEY_7
	Key8            Key = C.GLFW_KEY_8
	Key9            Key = C.GLFW_KEY_9
	KeySemicolon    Key = C.GLFW_KEY_SEMICOLON
	KeyEqual        Key = C.GLFW_KEY_EQUAL
	KeyA            Key = C.GLFW_KEY_A
	KeyB            Key = C.GLFW_KEY_B
	KeyC            Key = C.GLFW_KEY_C
	KeyD            Key = C.GLFW_KEY_D
	KeyE            Key = C.GLFW_KEY_E
	KeyF            Key = C.GLFW_KEY_F
	KeyG            Key = C.GLFW_KEY_G
	KeyH            Key = C.GLFW_KEY_H
	KeyI            Key = C.GLFW_KEY_I
	KeyJ            Key = C.GLFW_KEY_J
	KeyK            Key = C.GLFW_KEY_K
	KeyL            Key = C.GLFW_KEY_L
	KeyM            Key = C.GLFW_KEY_M
	KeyN            Key = C.GLFW_KEY_N
	KeyO            Key = C.GLFW_KEY_O
	KeyP            Key = C.GLFW_KEY_P
	KeyQ            Key = C.GLFW_KEY_Q
	KeyR            Key = C.GLFW_KEY_R
	KeyS            Key = C.GLFW_KEY_S
	KeyT            Key = C.GLFW_KEY_T
	KeyU            Key = C.GLFW_KEY_U
	KeyV            Key = C.GLFW_KEY_V
	KeyW            Key = C.GLFW_KEY_W
	KeyX            Key = C.GLFW_KEY_X
	KeyY            Key = C.GLFW_KEY_Y
	KeyZ            Key = C.GLFW_KEY_Z
	KeyLeftBracket  Key = C.GLFW_KEY_LEFT_BRACKET
	KeyBackslash    Key = C.GLFW_KEY_BACKSLASH
	KeyRightBracket Key = C.GLFW_KEY_RIGHT_BRACKET
	KeyGraveAccent  Key = C.GLFW_KEY_GRAVE_ACCENT
	KeyWorld1       Key = C.GLFW_KEY_WORLD_1
	KeyWorld2       Key = C.GLFW_KEY_WORLD_2
	KeyEscape       Key = C.GLFW_KEY_ESCAPE
	KeyEnter        Key = C.GLFW_KEY_ENTER
	KeyTab          Key = C.GLFW_KEY_TAB
	KeyBackspace    Key = C.GLFW_KEY_BACKSPACE
	KeyInsert       Key = C.GLFW_KEY_INSERT
	KeyDelete       Key = C.GLFW_KEY_DELETE
	KeyRight        Key = C.GLFW_KEY_RIGHT
	KeyLeft         Key = C.GLFW_KEY_LEFT
	KeyDown         Key = C.GLFW_KEY_DOWN
	KeyUp           Key = C.GLFW_KEY_UP
	KeyPageUp       Key = C.GLFW_KEY_PAGE_UP
	KeyPageDown     Key = C.GLFW_KEY_PAGE_DOWN
	KeyHome         Key = C.GLFW_KEY_HOME
	KeyEnd          Key = C.GLFW_KEY_END
	KeyCapsLock     Key = C.GLFW_KEY_CAPS_LOCK
	KeyScrollLock   Key = C.GLFW_KEY_SCROLL_LOCK
	KeyNumLock      Key = C.GLFW_KEY_NUM_LOCK
	KeyPrintScreen  Key = C.GLFW_KEY_PRINT_SCREEN
	KeyPause        Key = C.GLFW_KEY_PAUSE
	KeyF1           Key = C.GLFW_KEY_F1
	KeyF2           Key = C.GLFW_KEY_F2
	KeyF3           Key = C.GLFW_KEY_F3
	KeyF4           Key = C.GLFW_KEY_F4
	KeyF5           Key = C.GLFW_KEY_F5
	KeyF6           Key = C.GLFW_KEY_F6
	KeyF7           Key = C.GLFW_KEY_F7
	KeyF8           Key = C.GLFW_KEY_F8
	KeyF9           Key = C.GLFW_KEY_F9
	KeyF10          Key = C.GLFW_KEY_F10
	KeyF11          Key = C.GLFW_KEY_F11
	KeyF12          Key = C.GLFW_KEY_F12
	KeyF13          Key = C.GLFW_KEY_F13
	KeyF14          Key = C.GLFW_KEY_F14
	KeyF15          Key = C.GLFW_KEY_F15
	KeyF16          Key = C.GLFW_KEY_F16
	KeyF17          Key = C.GLFW_KEY_F17
	KeyF18          Key = C.GLFW_KEY_F18
	KeyF19          Key = C.GLFW_KEY_F19
	KeyF20          Key = C.GLFW_KEY_F20
	KeyF21          Key = C.GLFW_KEY_F21
	KeyF22          Key = C.GLFW_KEY_F22
	KeyF23          Key = C.GLFW_KEY_F23
	KeyF24          Key = C.GLFW_KEY_F24
	KeyF25          Key = C.GLFW_KEY_F25
	KeyKP0          Key = C.GLFW_KEY_KP_0
	KeyKP1          Key = C.GLFW_KEY_KP_1
	KeyKP2          Key = C.GLFW_KEY_KP_2
	KeyKP3          Key = C.GLFW_KEY_KP_3
	KeyKP4          Key = C.GLFW_KEY_KP_4
	KeyKP5          Key = C.GLFW_KEY_KP_5
	KeyKP6          Key = C.GLFW_KEY_KP_6
	KeyKP7          Key = C.GLFW_KEY_KP_7
	KeyKP8          Key = C.GLFW_KEY_KP_8
	KeyKP9          Key = C.GLFW_KEY_KP_9
	KeyKPDecimal    Key = C.GLFW_KEY_KP_DECIMAL
	KeyKPDivide     Key = C.GLFW_KEY_KP_DIVIDE
	KeyKPMultiply   Key = C.GLFW_KEY_KP_MULTIPLY
	KeyKPSubtract   Key = C.GLFW_KEY_KP_SUBTRACT
	KeyKPAdd        Key = C.GLFW_KEY_KP_ADD
	KeyKPEnter      Key = C.GLFW_KEY_KP_ENTER
	KeyKPEqual      Key = C.GLFW_KEY_KP_EQUAL
	KeyLeftShift    Key = C.GLFW_KEY_LEFT_SHIFT
	KeyLeftControl  Key = C.GLFW_KEY_LEFT_CONTROL
	KeyLeftAlt      Key = C.GLFW_KEY_LEFT_ALT
	KeyLeftSuper    Key = C.GLFW_KEY_LEFT_SUPER
	KeyRightShift   Key = C.GLFW_KEY_RIGHT_SHIFT
	KeyRightControl Key = C.GLFW_KEY_RIGHT_CONTROL
	KeyRightAlt     Key = C.GLFW_KEY_RIGHT_ALT
	KeyRightSuper   Key = C.GLFW_KEY_RIGHT_SUPER
	KeyMenu         Key = C.GLFW_KEY_MENU
	KeyLast         Key = C.GLFW_KEY_LAST
)

// ModifierKey corresponds to a modifier key.
type ModifierKey int

// Modifier keys.
const (
	ModShift    ModifierKey = C.GLFW_MOD_SHIFT
	ModControl  ModifierKey = C.GLFW_MOD_CONTROL
	ModAlt      ModifierKey = C.GLFW_MOD_ALT
	ModSuper    ModifierKey = C.GLFW_MOD_SUPER
	ModCapsLock ModifierKey = C.GLFW_MOD_CAPS_LOCK
	ModNumLock  ModifierKey = C.GLFW_MOD_NUM_LOCK
)

// MouseButton corresponds to a mouse button.
type MouseButton int

// Mouse buttons.
const (
	MouseButton1      MouseButton = C.GLFW_MOUSE_BUTTON_1
	MouseButton2      MouseButton = C.GLFW_MOUSE_BUTTON_2
	MouseButton3      MouseButton = C.GLFW_MOUSE_BUTTON_3
	MouseButton4      MouseButton = C.GLFW_MOUSE_BUTTON_4
	MouseButton5      MouseButton = C.GLFW_MOUSE_BUTTON_5
	MouseButton6      MouseButton = C.GLFW_MOUSE_BUTTON_6
	MouseButton7      MouseButton = C.GLFW_MOUSE_BUTTON_7
	MouseButton8      MouseButton = C.GLFW_MOUSE_BUTTON_8
	MouseButtonLast   MouseButton = C.GLFW_MOUSE_BUTTON_LAST
	MouseButtonLeft   MouseButton = C.GLFW_MOUSE_BUTTON_LEFT
	MouseButtonRight  MouseButton = C.GLFW_MOUSE_BUTTON_RIGHT
	MouseButtonMiddle MouseButton = C.GLFW_MOUSE_BUTTON_MIDDLE
)

// StandardCursor corresponds to a standard cursor icon.
type StandardCursor int

// Standard cursors
const (
	ArrowCursor        StandardCursor = C.GLFW_ARROW_CURSOR
	IBeamCursor        StandardCursor = C.GLFW_IBEAM_CURSOR
	CrosshairCursor    StandardCursor = C.GLFW_CROSSHAIR_CURSOR
	HandCursor         StandardCursor = C.GLFW_HAND_CURSOR
	HResizeCursor      StandardCursor = C.GLFW_HRESIZE_CURSOR
	VResizeCursor      StandardCursor = C.GLFW_VRESIZE_CURSOR
	PointingHandCursor StandardCursor = C.GLFW_POINTING_HAND_CURSOR
	ResizeEWCursor     StandardCursor = C.GLFW_RESIZE_EW_CURSOR
	ResizeNSCursor     StandardCursor = C.GLFW_RESIZE_NS_CURSOR
	ResizeNWSECursor   StandardCursor = C.GLFW_RESIZE_NWSE_CURSOR
	ResizeNESWCursor   StandardCursor = C.GLFW_RESIZE_NESW_CURSOR
	ResizeAllCursor    StandardCursor = C.GLFW_RESIZE_ALL_CURSOR
	NotAllowedCursor   StandardCursor = C.GLFW_NOT_ALLOWED_CURSOR
)

// Action corresponds to a key or button action.
type Action int

// Action types.
const (
	Release Action = C.GLFW_RELEASE // The key or button was released.
	Press   Action = C.GLFW_PRESS   // The key or button was pressed.
	Repeat  Action = C.GLFW_REPEAT  // The key was held down until it repeated.
)

// InputMode corresponds to an input mode.
type InputMode int

// Input modes.
const (
	CursorMode             InputMode = C.GLFW_CURSOR               // See Cursor mode values
	StickyKeysMode         InputMode = C.GLFW_STICKY_KEYS          // Value can be either 1 or 0
	StickyMouseButtonsMode InputMode = C.GLFW_STICKY_MOUSE_BUTTONS // Value can be either 1 or 0
	LockKeyMods            InputMode = C.GLFW_LOCK_KEY_MODS        // Value can be either 1 or 0
	RawMouseMotion         InputMode = C.GLFW_RAW_MOUSE_MOTION     // Value can be either 1 or 0
	IMEMode                InputMode = C.GLFW_IME                  // Value can be either 1 or 0
)

// Cursor mode values.
const (
	CursorNormal   int = C.GLFW_CURSOR_NORMAL
	CursorHidden   int = C.GLFW_CURSOR_HIDDEN
	CursorDisabled int = C.GLFW_CURSOR_DISABLED
	CursorCaptured int = C.GLFW_CURSOR_CAPTURED
)

// Cursor represents a cursor.
type Cursor struct {
	data *C.GLFWcursor
}

var fJoystickHolder func(joy Joystick, event PeripheralEvent)

//export goJoystickCB
func goJoystickCB(joy, event C.int) {
	fJoystickHolder(Joystick(joy), PeripheralEvent(event))
}

//export goMouseButtonCB
func goMouseButtonCB(window unsafe.Pointer, button, action, mods C.int) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fMouseButtonHolder(w, MouseButton(button), Action(action), ModifierKey(mods))
}

//export goCursorPosCB
func goCursorPosCB(window unsafe.Pointer, xpos, ypos C.double) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fCursorPosHolder(w, float64(xpos), float64(ypos))
}

//export goCursorEnterCB
func goCursorEnterCB(window unsafe.Pointer, entered C.int) {
	w := windows.get((*C.GLFWwindow)(window))
	hasEntered := glfwbool(entered)
	w.fCursorEnterHolder(w, hasEntered)
}

//export goScrollCB
func goScrollCB(window unsafe.Pointer, xoff, yoff C.double) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fScrollHolder(w, float64(xoff), float64(yoff))
}

//export goKeyCB
func goKeyCB(window unsafe.Pointer, key, scancode, action, mods C.int) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fKeyHolder(w, Key(key), int(scancode), Action(action), ModifierKey(mods))
}

//export goCharCB
func goCharCB(window unsafe.Pointer, character C.uint) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fCharHolder(w, rune(character))
}

//export goCharModsCB
func goCharModsCB(window unsafe.Pointer, character C.uint, mods C.int) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fCharModsHolder(w, rune(character), ModifierKey(mods))
}

//export goDropCB
func goDropCB(window unsafe.Pointer, count C.int, names **C.char) { // TODO: The types of name can be `**C.char` or `unsafe.Pointer`, use whichever is better.
	w := windows.get((*C.GLFWwindow)(window))
	namesSlice := make([]string, int(count)) // TODO: Make this better. This part is unfinished, hacky, probably not correct, and not idiomatic.
	for i := 0; i < int(count); i++ {        // TODO: Make this better. It should be cleaned up and vetted.
		var x *C.char                                                                                 // TODO: Make this better.
		p := (**C.char)(unsafe.Pointer(uintptr(unsafe.Pointer(names)) + uintptr(i)*unsafe.Sizeof(x))) // TODO: Make this better.
		namesSlice[i] = C.GoString(*p)                                                                // TODO: Make this better.
	}
	w.fDropHolder(w, namesSlice)
}

//export goDragCB
func goDragCB(window unsafe.Pointer, phase C.int, xpos C.double, ypos C.double) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fDragHolder(w, DragPhase(phase), float64(xpos), float64(ypos))
}

//export goTouchCB
func goTouchCB(window unsafe.Pointer, touchID C.int, phase C.int, xpos C.double, ypos C.double) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fTouchHolder(w, int(touchID), TouchPhase(phase), float64(xpos), float64(ypos))
}

//export goScrollExCB
func goScrollExCB(window unsafe.Pointer, xoff, yoff C.double, source, phase, mods C.int) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fScrollExHolder(w, float64(xoff), float64(yoff), ScrollSource(source), GesturePhase(phase), ModifierKey(mods))
}

//export goPinchCB
func goPinchCB(window unsafe.Pointer, scale C.double, phase C.int) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fPinchHolder(w, float64(scale), GesturePhase(phase))
}

//export goPreeditCB
func goPreeditCB(window unsafe.Pointer, preeditCount C.int, preeditString *C.uint, blockCount C.int, blockSizes *C.int, focusedBlock C.int, caret C.int) {
	w := windows.get((*C.GLFWwindow)(window))

	text := make([]rune, int(preeditCount))
	if preeditCount > 0 {
		for i, c := range unsafe.Slice(preeditString, int(preeditCount)) {
			text[i] = rune(c)
		}
	}

	blocks := make([]int, int(blockCount))
	if blockCount > 0 {
		for i, b := range unsafe.Slice(blockSizes, int(blockCount)) {
			blocks[i] = int(b)
		}
	}

	w.fPreeditHolder(w, text, blocks, int(focusedBlock), int(caret))
}

//export goIMEStatusCB
func goIMEStatusCB(window unsafe.Pointer) {
	w := windows.get((*C.GLFWwindow)(window))
	w.fIMEStatusHolder(w)
}

// GetInputMode returns the value of an input option of the window.
func (w *Window) GetInputMode(mode InputMode) int {
	ret := int(C.glfwGetInputMode(w.data, C.int(mode)))
	panicError()
	return ret
}

// SetInputMode sets an input option for the window.
func (w *Window) SetInputMode(mode InputMode, value int) {
	C.glfwSetInputMode(w.data, C.int(mode), C.int(value))
	if mode == CursorMode || mode == RawMouseMotion || mode == IMEMode {
		if err := acceptError(featureUnavailable, featureUnimplemented); err != nil {
			return
		}
	}
	panicError()
}

// RawMouseMotionSupported returns whether raw mouse motion is supported on the
// current system. This status does not change after GLFW has been initialized
// so you only need to check this once. If you attempt to enable raw motion on
// a system that does not support it, PlatformError will be emitted.
//
// Raw mouse motion is closer to the actual motion of the mouse across a
// surface. It is not affected by the scaling and acceleration applied to the
// motion of the desktop cursor. That processing is suitable for a cursor while
// raw motion is better for controlling for example a 3D camera. Because of
// this, raw mouse motion is only provided when the cursor is disabled.
//
// This function must only be called from the main thread.
func RawMouseMotionSupported() bool {
	return int(C.glfwRawMouseMotionSupported()) == True
}

// GetKeyScancode function returns the platform-specific scancode of the
// specified key.
//
// If the key is KeyUnknown or does not exist on the keyboard this method will
// return -1.
func GetKeyScancode(key Key) int {
	return int(C.glfwGetKeyScancode(C.int(key)))
}

// GetKey returns the last reported state of a keyboard key. The returned state
// is one of Press or Release. The higher-level state Repeat is only reported to
// the key callback.
//
// If the StickyKeys input mode is enabled, this function returns Press the first
// time you call this function after a key has been pressed, even if the key has
// already been released.
//
// The key functions deal with physical keys, with key tokens named after their
// use on the standard US keyboard layout. If you want to input text, use the
// Unicode character callback instead.
func (w *Window) GetKey(key Key) Action {
	ret := Action(C.glfwGetKey(w.data, C.int(key)))
	panicError()
	return ret
}

// GetKeyName returns the localized name of the specified printable key.
//
// If the key is glfw.KeyUnknown, the scancode is used, otherwise the scancode is ignored.
func GetKeyName(key Key, scancode int) string {
	ret := C.glfwGetKeyName(C.int(key), C.int(scancode))
	panicError()
	return C.GoString(ret)
}

// GetMouseButton returns the last state reported for the specified mouse button.
//
// If the StickyMouseButtons input mode is enabled, this function returns Press
// the first time you call this function after a mouse button has been pressed,
// even if the mouse button has already been released.
func (w *Window) GetMouseButton(button MouseButton) Action {
	ret := Action(C.glfwGetMouseButton(w.data, C.int(button)))
	panicError()
	return ret
}

// GetCursorPos returns the last reported position of the cursor.
//
// If the cursor is disabled (with CursorDisabled) then the cursor position is
// unbounded and limited only by the minimum and maximum values of a double.
//
// The coordinate can be converted to their integer equivalents with the floor
// function. Casting directly to an integer type works for positive coordinates,
// but fails for negative ones.
func (w *Window) GetCursorPos() (x, y float64) {
	var xpos, ypos C.double
	C.glfwGetCursorPos(w.data, &xpos, &ypos)
	panicError()
	return float64(xpos), float64(ypos)
}

// SetCursorPos sets the position of the cursor. The specified window must
// be focused. If the window does not have focus when this function is called,
// it fails silently.
//
// If the cursor is disabled (with CursorDisabled) then the cursor position is
// unbounded and limited only by the minimum and maximum values of a double.
func (w *Window) SetCursorPos(xpos, ypos float64) {
	C.glfwSetCursorPos(w.data, C.double(xpos), C.double(ypos))
	if err := acceptError(featureUnavailable); err != nil {
		return
	}
	panicError()
}

// CreateCursor creates a new custom cursor image that can be set for a window with SetCursor.
// The cursor can be destroyed with Destroy. Any remaining cursors are destroyed by Terminate.
//
// The image is ideally provided in the form of *image.NRGBA.
// The pixels are 32-bit, little-endian, non-premultiplied RGBA, i.e. eight
// bits per channel with the red channel first. They are arranged canonically
// as packed sequential rows, starting from the top-left corner. If the image
// type is not *image.NRGBA, it will be converted to it.
//
// The cursor hotspot is specified in pixels, relative to the upper-left corner of the cursor image.
// Like all other coordinate systems in GLFW, the X-axis points to the right and the Y-axis points down.
func CreateCursor(img image.Image, xhot, yhot int) *Cursor {
	imgC, free := imageToGLFW(img)

	c := C.glfwCreateCursor(&imgC, C.int(xhot), C.int(yhot))

	free()
	panicError()

	return &Cursor{c}
}

// CreateStandardCursor returns a cursor with a standard shape,
// that can be set for a window with SetCursor.
func CreateStandardCursor(shape StandardCursor) *Cursor {
	c := C.glfwCreateStandardCursor(C.int(shape))
	if c == nil {
		if err := acceptError(CursorUnavailable); err != nil {
			return nil
		}
		panicError()
		return nil
	}
	panicError()
	return &Cursor{c}
}

// Destroy destroys a cursor previously created with CreateCursor.
// Any remaining cursors will be destroyed by Terminate.
func (c *Cursor) Destroy() {
	C.glfwDestroyCursor(c.data)
	panicError()
}

// SetCursor sets the cursor image to be used when the cursor is over the client area
// of the specified window. The set cursor will only be visible when the cursor mode of the
// window is CursorNormal.
//
// On some platforms, the set cursor may not be visible unless the window also has input focus.
func (w *Window) SetCursor(c *Cursor) {
	if c == nil {
		C.glfwSetCursor(w.data, nil)
	} else {
		C.glfwSetCursor(w.data, c.data)
	}
	panicError()
}

// JoystickCallback is the joystick configuration callback.
type JoystickCallback func(joy Joystick, event PeripheralEvent)

// SetJoystickCallback sets the joystick configuration callback, or removes the
// currently set callback. This is called when a joystick is connected to or
// disconnected from the system.
func SetJoystickCallback(cbfun JoystickCallback) (previous JoystickCallback) {
	previous = fJoystickHolder
	fJoystickHolder = cbfun
	if cbfun == nil {
		C.glfwSetJoystickCallback(nil)
	} else {
		C.glfwSetJoystickCallbackCB()
	}
	panicError()
	return previous
}

// KeyCallback is the key callback.
type KeyCallback func(w *Window, key Key, scancode int, action Action, mods ModifierKey)

// SetKeyCallback sets the key callback which is called when a key is pressed,
// repeated or released.
//
// The key functions deal with physical keys, with layout independent key tokens
// named after their values in the standard US keyboard layout. If you want to
// input text, use the SetCharCallback instead.
//
// When a window loses focus, it will generate synthetic key release events for
// all pressed keys. You can tell these events from user-generated events by the
// fact that the synthetic ones are generated after the window has lost focus,
// i.e. Focused will be false and the focus callback will have already been
// called.
func (w *Window) SetKeyCallback(cbfun KeyCallback) (previous KeyCallback) {
	previous = w.fKeyHolder
	w.fKeyHolder = cbfun
	if cbfun == nil {
		C.glfwSetKeyCallback(w.data, nil)
	} else {
		C.glfwSetKeyCallbackCB(w.data)
	}
	panicError()
	return previous
}

// CharCallback is the character callback.
type CharCallback func(w *Window, char rune)

// SetCharCallback sets the character callback which is called when a
// Unicode character is input.
//
// The character callback is intended for Unicode text input. As it deals with
// characters, it is keyboard layout dependent, whereas the
// key callback is not. Characters do not map 1:1
// to physical keys, as a key may produce zero, one or more characters. If you
// want to know whether a specific physical key was pressed or released, see
// the key callback instead.
//
// The character callback behaves as system text input normally does and will
// not be called if modifier keys are held down that would prevent normal text
// input on that platform, for example a Super (Command) key on OS X or Alt key
// on Windows. There is a character with modifiers callback that receives these events.
func (w *Window) SetCharCallback(cbfun CharCallback) (previous CharCallback) {
	previous = w.fCharHolder
	w.fCharHolder = cbfun
	if cbfun == nil {
		C.glfwSetCharCallback(w.data, nil)
	} else {
		C.glfwSetCharCallbackCB(w.data)
	}
	panicError()
	return previous
}

// CharModsCallback is the character with modifiers callback.
type CharModsCallback func(w *Window, char rune, mods ModifierKey)

// SetCharModsCallback sets the character with modifiers callback which is called when a
// Unicode character is input regardless of what modifier keys are used.
//
// Deprecated: Scheduled for removal in version 4.0.
//
// The character with modifiers callback is intended for implementing custom
// Unicode character input. For regular Unicode text input, see the
// character callback. Like the character callback, the character with modifiers callback
// deals with characters and is keyboard layout dependent. Characters do not
// map 1:1 to physical keys, as a key may produce zero, one or more characters.
// If you want to know whether a specific physical key was pressed or released,
// see the key callback instead.
func (w *Window) SetCharModsCallback(cbfun CharModsCallback) (previous CharModsCallback) {
	previous = w.fCharModsHolder
	w.fCharModsHolder = cbfun
	if cbfun == nil {
		C.glfwSetCharModsCallback(w.data, nil)
	} else {
		C.glfwSetCharModsCallbackCB(w.data)
	}
	panicError()
	return previous
}

// MouseButtonCallback is the mouse button callback.
type MouseButtonCallback func(w *Window, button MouseButton, action Action, mods ModifierKey)

// SetMouseButtonCallback sets the mouse button callback which is called when a
// mouse button is pressed or released.
//
// When a window loses focus, it will generate synthetic mouse button release
// events for all pressed mouse buttons. You can tell these events from
// user-generated events by the fact that the synthetic ones are generated after
// the window has lost focus, i.e. Focused will be false and the focus
// callback will have already been called.
func (w *Window) SetMouseButtonCallback(cbfun MouseButtonCallback) (previous MouseButtonCallback) {
	previous = w.fMouseButtonHolder
	w.fMouseButtonHolder = cbfun
	if cbfun == nil {
		C.glfwSetMouseButtonCallback(w.data, nil)
	} else {
		C.glfwSetMouseButtonCallbackCB(w.data)
	}
	panicError()
	return previous
}

// CursorPosCallback the cursor position callback.
type CursorPosCallback func(w *Window, xpos float64, ypos float64)

// SetCursorPosCallback sets the cursor position callback which is called
// when the cursor is moved. The callback is provided with the position relative
// to the upper-left corner of the client area of the window.
func (w *Window) SetCursorPosCallback(cbfun CursorPosCallback) (previous CursorPosCallback) {
	previous = w.fCursorPosHolder
	w.fCursorPosHolder = cbfun
	if cbfun == nil {
		C.glfwSetCursorPosCallback(w.data, nil)
	} else {
		C.glfwSetCursorPosCallbackCB(w.data)
	}
	panicError()
	return previous
}

// CursorEnterCallback is the cursor boundary crossing callback.
type CursorEnterCallback func(w *Window, entered bool)

// SetCursorEnterCallback the cursor boundary crossing callback which is called
// when the cursor enters or leaves the client area of the window.
func (w *Window) SetCursorEnterCallback(cbfun CursorEnterCallback) (previous CursorEnterCallback) {
	previous = w.fCursorEnterHolder
	w.fCursorEnterHolder = cbfun
	if cbfun == nil {
		C.glfwSetCursorEnterCallback(w.data, nil)
	} else {
		C.glfwSetCursorEnterCallbackCB(w.data)
	}
	panicError()
	return previous
}

// ScrollCallback is the scroll callback.
type ScrollCallback func(w *Window, xoff float64, yoff float64)

// SetScrollCallback sets the scroll callback which is called when a scrolling
// device is used, such as a mouse wheel or scrolling area of a touchpad.
func (w *Window) SetScrollCallback(cbfun ScrollCallback) (previous ScrollCallback) {
	previous = w.fScrollHolder
	w.fScrollHolder = cbfun
	if cbfun == nil {
		C.glfwSetScrollCallback(w.data, nil)
	} else {
		C.glfwSetScrollCallbackCB(w.data)
	}
	panicError()
	return previous
}

// DropCallback is the drop callback.
type DropCallback func(w *Window, names []string)

// SetDropCallback sets the drop callback which is called when an object
// is dropped over the window.
func (w *Window) SetDropCallback(cbfun DropCallback) (previous DropCallback) {
	previous = w.fDropHolder
	w.fDropHolder = cbfun
	if cbfun == nil {
		C.glfwSetDropCallback(w.data, nil)
	} else {
		C.glfwSetDropCallbackCB(w.data)
	}
	panicError()
	return previous
}

// DragPhase is the stage of a drag-motion event reported to a DragCallback
// (a belluikit/glfw extension, fyne #708).
type DragPhase int

const (
	// DragEnter reports that a drag has entered the window's content area.
	DragEnter DragPhase = C.GLFW_DRAG_ENTER
	// DragOver reports that a drag is moving over the window's content area.
	DragOver DragPhase = C.GLFW_DRAG_OVER
	// DragLeave reports that a drag has left the window without dropping.
	DragLeave DragPhase = C.GLFW_DRAG_LEAVE
)

// DragCallback is the drag-motion callback. Unlike DropCallback (the final
// drop), it is called while a drag is in progress over the window so the app
// can render hover feedback. x and y are content-area coordinates (0 on
// DragLeave). See SetDragCallback.
type DragCallback func(w *Window, phase DragPhase, x, y float64)

// SetDragCallback sets the drag-motion callback which is called while a drag is
// in progress over the window (on enter, on each move, and on leave), a
// belluikit/glfw extension (fyne #708). It is delivered on platforms whose
// native drag protocol exposes it (X11 XDND, macOS NSDraggingDestination); on
// others it simply never fires and only the drop is reported (SetDropCallback).
func (w *Window) SetDragCallback(cbfun DragCallback) (previous DragCallback) {
	previous = w.fDragHolder
	w.fDragHolder = cbfun
	if cbfun == nil {
		C.glfwSetDragCallback(w.data, nil)
	} else {
		C.glfwSetDragCallbackCB(w.data)
	}
	panicError()
	return previous
}

// TouchPhase is the stage of a touch event reported to a TouchCallback
// (a belluikit/glfw extension, belluikit/glfw#1).
type TouchPhase int

const (
	// TouchBegin reports that a touch point has been placed on the window's
	// content area.
	TouchBegin TouchPhase = C.GLFW_TOUCH_BEGIN
	// TouchMove reports that a touch point has moved within the window's
	// content area.
	TouchMove TouchPhase = C.GLFW_TOUCH_MOVE
	// TouchEnd reports that a touch point has been lifted.
	TouchEnd TouchPhase = C.GLFW_TOUCH_END
	// TouchCancel reports that the system took the touch sequence over (e.g.
	// as a global gesture); the touch point must be discarded without acting
	// on it.
	TouchCancel TouchPhase = C.GLFW_TOUCH_CANCEL
)

// TouchCallback is the touch callback. touchID identifies the touch point
// among those currently down (it may be reused after TouchEnd/TouchCancel);
// x and y are content-area coordinates. On TouchCancel they are the last
// known position, or 0 where the platform does not report one. See
// SetTouchCallback.
type TouchCallback func(w *Window, touchID int, phase TouchPhase, x, y float64)

// SetTouchCallback sets the touch callback, which reports touchscreen
// contacts on the window's content area independently of the emulated mouse —
// a belluikit/glfw extension (belluikit/glfw#1). Touch is delivered on
// Windows (WM_POINTER), Wayland (wl_touch) and X11 with XInput 2.2 or later
// (belluikit/bellui#1515); elsewhere the callback simply never fires (on macOS,
// and on an older X server, touch continues to arrive as an emulated mouse).
//
// Setting a callback deliberately changes platform behavior: on Windows,
// touches are consumed as touch events while a callback is set, suppressing
// the system's legacy mouse emulation for them — including tap-to-left-click
// and the press-and-hold promotion to right-click; pass nil to restore the
// legacy behavior. On X11 the window selects XInput 2.2 touch events while a
// callback is set, which stops the server emulating a mouse for its touches
// in the same way; X11 never reports TouchCancel, because a sequence a window
// manager's touch grab takes never reaches the window. On Wayland, touches
// previously did nothing at all.
//
// Setting or removing the callback while touch points are down truncates
// their sequences: a point already down when the callback is set reports
// moves and its end without a preceding TouchBegin, and a point down when
// the callback is removed never reports an end. A rare system-side
// cancellation may likewise carry an id that never began. The callback must
// tolerate ids it has not seen begin (typically by ignoring them).
func (w *Window) SetTouchCallback(cbfun TouchCallback) (previous TouchCallback) {
	previous = w.fTouchHolder
	w.fTouchHolder = cbfun
	if cbfun == nil {
		C.glfwSetTouchCallback(w.data, nil)
	} else {
		C.glfwSetTouchCallbackCB(w.data)
	}
	panicError()
	return previous
}

// GetMouseButtonPos returns where the click being reported happened, relative
// to the content area. It is a belluikit/glfw extension
// (belluikit/bellui#2112) for use at the start of a MouseButtonCallback.
// GetCursorPos returns where the cursor is now, which is another place when
// the click waited for a busy application and the user moved on.
//
// Outside of the callback, while the cursor is disabled and on Wayland it
// returns what GetCursorPos does. A Wayland button event carries no position,
// but always follows the motion that led to it.
func (w *Window) GetMouseButtonPos() (x, y float64) {
	var xpos, ypos C.double
	C.glfwGetMouseButtonPos(w.data, &xpos, &ypos)
	panicError()
	return float64(xpos), float64(ypos)
}

// GetInputEventTime returns when the click or touch being reported happened.
// It is a belluikit/glfw extension (belluikit/bellui#2081) for use at the start
// of a MouseButtonCallback or TouchCallback. Clicks that waited for a busy
// application are reported right after each other however far apart they were;
// their times tell.
//
// The time runs on a clock of the platform's own: compare it only with other
// times from this function. ok is false outside of those callbacks, and for an
// event with no time, such as a release GLFW reports itself when the window
// loses the focus.
func GetInputEventTime() (at time.Duration, ok bool) {
	var seconds C.double
	ok = glfwbool(C.glfwGetInputEventTime(&seconds))
	panicError()
	return time.Duration(float64(seconds) * float64(time.Second)), ok
}

// ScrollSource is the device a scroll reported to a ScrollExCallback came
// from (belluikit/glfw#13).
type ScrollSource int

// Scroll sources.
const (
	// ScrollSourceUnknown: the platform does not say.
	ScrollSourceUnknown ScrollSource = C.GLFW_SCROLL_SOURCE_UNKNOWN
	// ScrollSourceWheel: a mouse wheel, which scrolls in steps and has no
	// gesture.
	ScrollSourceWheel ScrollSource = C.GLFW_SCROLL_SOURCE_WHEEL
	// ScrollSourceTouchpad: a touch surface scrolled with fingers, a
	// trackpad or a Magic Mouse's top. Its scrolls form gestures with phases.
	ScrollSourceTouchpad ScrollSource = C.GLFW_SCROLL_SOURCE_TOUCHPAD
)

// GesturePhase is the stage of a trackpad gesture reported to a
// ScrollExCallback or a PinchCallback (belluikit/glfw#13).
type GesturePhase int

// Gesture phases.
const (
	// GesturePhaseNone: not part of a gesture, a wheel step, or a platform
	// that does not report phases.
	GesturePhaseNone GesturePhase = C.GLFW_GESTURE_PHASE_NONE
	// GesturePhaseBegan: the first event of a gesture, as the fingers start
	// moving.
	GesturePhaseBegan GesturePhase = C.GLFW_GESTURE_PHASE_BEGAN
	// GesturePhaseChanged: the fingers moved.
	GesturePhaseChanged GesturePhase = C.GLFW_GESTURE_PHASE_CHANGED
	// GesturePhaseEnded: the fingers lifted. The offsets are zero, or the
	// scale 1.
	GesturePhaseEnded GesturePhase = C.GLFW_GESTURE_PHASE_ENDED
	// GesturePhaseCancelled: the system took the gesture over, or the
	// fingers lifted before it moved; treat it like an end.
	GesturePhaseCancelled GesturePhase = C.GLFW_GESTURE_PHASE_CANCELLED
	// GesturePhaseMomentum: a scroll the system added after the fingers
	// lifted, as the content coasts to a stop. Never reported for pinches.
	GesturePhaseMomentum GesturePhase = C.GLFW_GESTURE_PHASE_MOMENTUM
)

// ScrollExCallback is the extended scroll callback. xoff and yoff are as
// for a ScrollCallback, and zero at the end of a gesture. mods are the
// modifiers the platform reports on the event itself, which can differ from
// the keys held down: a Windows precision touchpad sends a pinch as a wheel
// event with ModControl set and no key pressed. See SetScrollExCallback.
type ScrollExCallback func(w *Window, xoff, yoff float64, source ScrollSource, phase GesturePhase, mods ModifierKey)

// SetScrollExCallback sets the extended scroll callback, a belluikit/glfw
// extension (belluikit/glfw#13). It reports every scroll the plain callback
// does, with its source, gesture phase and modifiers, and also the
// zero-offset events that start, end or cancel a gesture.
//
// While it is set it replaces the callback set with SetScrollCallback, which
// is not called, so no scroll is reported twice; pass nil to go back to it.
//
// macOS reports the source (touchpad for an event with a gesture phase,
// otherwise wheel), every phase and the modifiers. Wayland reports the source
// (touchpad for a finger scroll, wheel for a wheel), began, changed, ended at
// the axis stop and cancelled when the pointer leaves mid-scroll, but no
// momentum, since Wayland adds no coast. On Wayland a high-resolution wheel's
// steps finer than a notch arrive as fractional offsets where the compositor
// offers seat version 8, and rounded to whole notches below it. Windows and
// X11 report the modifiers, with the source unknown and the phase none; on
// Windows they include the control and shift the wheel message carries.
func (w *Window) SetScrollExCallback(cbfun ScrollExCallback) (previous ScrollExCallback) {
	previous = w.fScrollExHolder
	w.fScrollExHolder = cbfun
	if cbfun == nil {
		C.glfwSetScrollExCallback(w.data, nil)
	} else {
		C.glfwSetScrollExCallbackCB(w.data)
	}
	panicError()
	return previous
}

// PinchCallback is the pinch callback. scale is the change in size since the
// previous event of the same pinch: above 1 the fingers moved apart, below 1
// together; multiply successive values for the total. It is 1 when the
// gesture ends or is cancelled. See SetPinchCallback.
type PinchCallback func(w *Window, scale float64, phase GesturePhase)

// SetPinchCallback sets the pinch callback, a belluikit/glfw extension
// (belluikit/glfw#13), called as two fingers pinch on a trackpad over the
// window. Pinches are reported on macOS, and on Wayland where the compositor
// offers zwp_pointer_gestures_v1 and passes the pinch on to the window.
// Elsewhere the callback never fires. A Windows precision touchpad sends a
// pinch as ctrl+wheel instead, which the extended scroll callback reports
// with ModControl.
func (w *Window) SetPinchCallback(cbfun PinchCallback) (previous PinchCallback) {
	previous = w.fPinchHolder
	w.fPinchHolder = cbfun
	if cbfun == nil {
		C.glfwSetPinchCallback(w.data, nil)
	} else {
		C.glfwSetPinchCallbackCB(w.data)
	}
	panicError()
	return previous
}

// Present returns whether the specified joystick is present.
//
// There is no need to call this function before other methods of Joystick type
// as they all check for presence before performing any other work.
//
// This function must only be called from the main thread.
func (joy Joystick) Present() bool {
	return glfwbool(C.glfwJoystickPresent(C.int(joy)))
}

// GetAxes returns the values of all axes of the specified joystick. Each
// element in the array is a value between -1.0 and 1.0.
//
// If the specified joystick is not present this function will return nil but
// will not generate an error. This can be used instead of first calling
// Present.
//
// This function must only be called from the main thread.
func (joy Joystick) GetAxes() []float32 {
	var length int

	axis := C.glfwGetJoystickAxes(C.int(joy), (*C.int)(unsafe.Pointer(&length)))
	if axis == nil {
		return nil
	}

	a := make([]float32, length)
	for i := 0; i < length; i++ {
		a[i] = float32(C.GetAxisAtIndex(axis, C.int(i)))
	}
	return a
}

// GetButtons returns the state of all buttons of the specified joystick. Each
// element in the array is either Press or Release.
//
// For backward compatibility with earlier versions that did not have GetHats,
// the button array also includes all hats, each represented as four buttons.
// The hats are in the same order as returned by GetHats and are in the order
// up, right, down and left. To disable these extra buttons, set the
// JoystickHatButtons init hint before initialization.
//
// If the specified joystick is not present this function will return nil but
// will not generate an error. This can be used instead of first calling
// Present.
//
// This function must only be called from the main thread.
func (joy Joystick) GetButtons() []Action {
	var length int

	buttons := C.glfwGetJoystickButtons(
		C.int(joy),
		(*C.int)(unsafe.Pointer(&length)),
	)
	if buttons == nil {
		return nil
	}

	b := make([]Action, length)
	for i := 0; i < length; i++ {
		b[i] = Action(C.GetButtonsAtIndex(buttons, C.int(i)))
	}
	return b
}

// GetHats returns the state of all hats of the specified joystick.
//
// If the specified joystick is not present this function will return nil but
// will not generate an error. This can be used instead of first calling
// Present.
//
// This function must only be called from the main thread.
func (joy Joystick) GetHats() []JoystickHatState {
	var length int

	hats := C.glfwGetJoystickHats(C.int(joy), (*C.int)(unsafe.Pointer(&length)))
	if hats == nil {
		return nil
	}

	b := make([]JoystickHatState, length)
	for i := 0; i < length; i++ {
		b[i] = JoystickHatState(C.GetButtonsAtIndex(hats, C.int(i)))
	}
	return b
}

// GetName returns the name, encoded as UTF-8, of the specified joystick.
//
// If the specified joystick is not present this function will return nil but
// will not generate an error. This can be used instead of first calling
// Present.
//
// This function must only be called from the main thread.
func (joy Joystick) GetName() string {
	jn := C.glfwGetJoystickName(C.int(joy))
	return C.GoString(jn)
}

// GetGUID returns the SDL compatible GUID, as a UTF-8 encoded
// hexadecimal string, of the specified joystick.
//
// The GUID is what connects a joystick to a gamepad mapping. A connected
// joystick will always have a GUID even if there is no gamepad mapping
// assigned to it.
//
// If the specified joystick is not present this function will return empty
// string but will not generate an error. This can be used instead of first
// calling JoystickPresent.
//
// The GUID uses the format introduced in SDL 2.0.5. This GUID tries to uniquely
// identify the make and model of a joystick but does not identify a specific
// unit, e.g. all wired Xbox 360 controllers will have the same GUID on that
// platform. The GUID for a unit may vary between platforms depending on what
// hardware information the platform specific APIs provide.
//
// This function must only be called from the main thread.
func (joy Joystick) GetGUID() string {
	guid := C.glfwGetJoystickGUID(C.int(joy))
	return C.GoString(guid)
}

// SetUserPointer sets the user-defined pointer of the joystick. The current value
// is retained until the joystick is disconnected. The initial value is nil.
//
// This function may be called from the joystick callback, even for a joystick
// that is being disconnected.
//
// This function may be called from any thread. Access is not synchronized.
func (joy Joystick) SetUserPointer(pointer unsafe.Pointer) {
	C.glfwSetJoystickUserPointer(C.int(joy), pointer)
}

// GetUserPointer returns the current value of the user-defined pointer of the
// joystick. The initial value is nil.
//
// This function may be called from the joystick callback, even for a joystick
// that is being disconnected.
//
// This function may be called from any thread. Access is not synchronized.
func (joy Joystick) GetUserPointer() unsafe.Pointer {
	return C.glfwGetJoystickUserPointer(C.int(joy))
}

// IsGamepad returns whether the specified joystick is both present and
// has a gamepad mapping.
//
// If the specified joystick is present but does not have a gamepad mapping this
// function will return false but will not generate an error. Call Present to
// check if a joystick is present regardless of whether it has a mapping.
//
// This function must only be called from the main thread.
func (joy Joystick) IsGamepad() bool {
	return glfwbool(C.glfwJoystickIsGamepad(C.int(joy)))
}

// UpdateGamepadMappings parses the specified ASCII encoded string and updates
// the internal list with any gamepad mappings it finds. This string may contain
// either a single gamepad mapping or many mappings separated by newlines. The
// parser supports the full format of the gamecontrollerdb.txt source file
// including empty lines and comments.
//
// See Gamepad mappings for a description of the format.
//
// If there is already a gamepad mapping for a given GUID in the internal list,
// it will be replaced by the one passed to this function. If the library is
// terminated and re-initialized the internal list will revert to the built-in
// default.
//
// This function must only be called from the main thread.
func UpdateGamepadMappings(mapping string) bool {
	m := C.CString(mapping)
	defer C.free(unsafe.Pointer(m))
	return glfwbool(C.glfwUpdateGamepadMappings(m))
}

// GetGamepadName returns the human-readable name of the gamepad from the
// gamepad mapping assigned to the specified joystick.
//
// If the specified joystick is not present or does not have a gamepad mapping
// this function will return empty string but will not generate an error. Call
// Present to check whether it is present regardless of whether it has a
// mapping.
//
// This function must only be called from the main thread.
func (joy Joystick) GetGamepadName() string {
	gn := C.glfwGetGamepadName(C.int(joy))
	return C.GoString(gn)
}

// GetGamepadState retrives the state of the specified joystick remapped to an
// Xbox-like gamepad.
//
// If the specified joystick is not present or does not have a gamepad mapping
// this function will return nil but will not generate an error. Call
// Present to check whether it is present regardless of whether it has a
// mapping.
//
// The Guide button may not be available for input as it is often hooked by the
// system or the Steam client.
//
// Not all devices have all the buttons or axes provided by GamepadState.
// Unavailable buttons and axes will always report Release and 0.0 respectively.
//
// This function must only be called from the main thread.
func (joy Joystick) GetGamepadState() *GamepadState {
	var (
		gs  GamepadState
		cgs C.GLFWgamepadstate
	)

	ret := C.glfwGetGamepadState(C.int(joy), &cgs)
	if ret == C.GLFW_FALSE {
		return nil
	}

	for i := 0; i < 15; i++ {
		gs.Buttons[i] = Action(C.GetGamepadButtonAtIndex(&cgs, C.int(i)))
	}

	for i := 0; i < 6; i++ {
		gs.Axes[i] = float32(C.GetGamepadAxisAtIndex(&cgs, C.int(i)))
	}

	return &gs
}

// PreeditCallback is the callback for preedit (IME composition) text.
//
// preeditString is the full composing text as runes. blockSizes partitions
// preeditString into highlight blocks (the sum of blockSizes equals
// len(preeditString)); focusedBlock is the index into blockSizes of the block
// currently focused by the IME (or -1 if none). caret is the cursor position
// within preeditString, in runes. An empty preeditString signals that the
// composition has been committed or cancelled.
type PreeditCallback func(w *Window, preeditString []rune, blockSizes []int, focusedBlock int, caret int)

// SetPreeditCallback sets the preedit callback of the window, which is called
// whenever the composing (preedit) text of the Input Method Editor changes.
//
// This is the desktop counterpart used to drive inline IME composition. Use it
// together with SetPreeditCursorRectangle to position the candidate window and
// SetIMEStatusCallback to track IME on/off changes.
func (w *Window) SetPreeditCallback(cbfun PreeditCallback) (previous PreeditCallback) {
	previous = w.fPreeditHolder
	w.fPreeditHolder = cbfun
	if cbfun == nil {
		C.glfwSetPreeditCallback(w.data, nil)
	} else {
		C.glfwSetPreeditCallbackCB(w.data)
	}
	panicError()
	return previous
}

// IMEStatusCallback is the callback for IME on/off status changes.
type IMEStatusCallback func(w *Window)

// SetIMEStatusCallback sets the IME status callback of the window, which is
// called whenever the IME is switched on or off. Query the current state with
// GetInputMode(IMEMode).
func (w *Window) SetIMEStatusCallback(cbfun IMEStatusCallback) (previous IMEStatusCallback) {
	previous = w.fIMEStatusHolder
	w.fIMEStatusHolder = cbfun
	if cbfun == nil {
		C.glfwSetIMEStatusCallback(w.data, nil)
	} else {
		C.glfwSetIMEStatusCallbackCB(w.data)
	}
	panicError()
	return previous
}

// SetPreeditCursorRectangle notifies the IME where the text cursor is so that
// the candidate window can be positioned. The rectangle is given in window
// content coordinates (pixels), with the origin at the upper-left corner.
func (w *Window) SetPreeditCursorRectangle(x, y, width, height int) {
	C.glfwSetPreeditCursorRectangle(w.data, C.int(x), C.int(y), C.int(width), C.int(height))
	panicError()
}

// GetPreeditCursorRectangle returns the preedit cursor rectangle previously set
// with SetPreeditCursorRectangle, in window content coordinates.
func (w *Window) GetPreeditCursorRectangle() (x, y, width, height int) {
	var cx, cy, cw, ch C.int
	C.glfwGetPreeditCursorRectangle(w.data, &cx, &cy, &cw, &ch)
	panicError()
	return int(cx), int(cy), int(cw), int(ch)
}

// ResetPreeditText resets (clears) the current IME composition text.
func (w *Window) ResetPreeditText() {
	C.glfwResetPreeditText(w.data)
	panicError()
}
