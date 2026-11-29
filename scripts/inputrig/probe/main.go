// Command gestureprobe opens a maximized GLFW window and logs every extended
// scroll and pinch callback, one line each, for glfw#14 and glfw#17.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/belluikit/glfw"
)

func init() { runtime.LockOSThread() }

func main() {
	secs := 30
	if len(os.Args) > 1 {
		secs, _ = strconv.Atoi(os.Args[1])
	}
	if err := glfw.Init(); err != nil {
		panic(err)
	}
	defer glfw.Terminate()
	fmt.Println("probe platform", glfw.GetPlatform())
	glfw.WindowHint(glfw.Maximized, glfw.True)
	w, err := glfw.CreateWindow(800, 600, "gestureprobe", nil, nil)
	if err != nil {
		panic(err)
	}
	w.MakeContextCurrent()
	start := time.Now()
	ms := func() int64 { return time.Since(start).Milliseconds() }
	w.SetScrollExCallback(func(_ *glfw.Window, x, y float64, src glfw.ScrollSource, ph glfw.GesturePhase, mods glfw.ModifierKey) {
		fmt.Printf("scroll t=%d x=%g y=%g src=%d phase=%d mods=%d\n", ms(), x, y, src, ph, mods)
	})
	w.SetPinchCallback(func(_ *glfw.Window, scale float64, ph glfw.GesturePhase) {
		fmt.Printf("pinch t=%d scale=%.17g phase=%d\n", ms(), scale, ph)
	})
	w.SetCharCallback(func(_ *glfw.Window, r rune) { fmt.Printf("char t=%d %q\n", ms(), r) })
	w.SetCursorEnterCallback(func(_ *glfw.Window, in bool) { fmt.Printf("enter t=%d %v\n", ms(), in) })
	fmt.Println("probe ready")
	for time.Since(start) < time.Duration(secs)*time.Second && !w.ShouldClose() {
		w.SwapBuffers()
		glfw.WaitEventsTimeout(0.05)
	}
	fmt.Println("probe exit")
}
