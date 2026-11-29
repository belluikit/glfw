# Input rig: real input through a Wayland compositor

The integration suite (`scripts/run-integration.sh`) drives sway through a
virtual pointer, which can send whole wheel notches, finger scrolls and axis
stops, but not a high-resolution wheel's fine steps or a touchpad gesture.
This rig covers those. It plugs virtual devices into the kernel through
`/dev/uinput`, so libinput and the compositor treat them as real hardware, and
logs what GLFW's callbacks report.

## What it needs

- Linux with a GNOME (mutter) session on Wayland. It was set up on Ubuntu
  24.04 with GNOME Shell 50.
- `sudo -n` for `/dev/uinput`.
- Go, and the GLFW build packages from the top-level README.

## Running it

From the repository root, inside the session or over ssh to it:

```sh
sh scripts/inputrig/run.sh wheel   # high-resolution wheel (belluikit/glfw#17)
sh scripts/inputrig/run.sh keys    # typed letters, which need the keymap
sh scripts/inputrig/run.sh swipe   # two-finger touchpad scrolls
sh scripts/inputrig/run.sh pinch   # a pinch out, then in (belluikit/glfw#14)
sh scripts/inputrig/run.sh pinchcancel   # a pinch a third finger cancels
```

Each run builds the probe and the injectors with a fresh Go cache, so a C
change in the working tree is never masked by a cached build. It starts the
probe, a maximized window that logs every callback one line each, then plays
the scenario on a new virtual device and checks the log. The last line is
`PASS <scenario>: ...`, or `FAIL` with what came and what was expected.

Over ssh the probe goes to `wayland-0` in `/run/user/$UID`. Set
`WAYLAND_DISPLAY` and `XDG_RUNTIME_DIR` for another session.

## What each scenario expects

- **wheel**: 4 whole notches up, 8 quarter notches down, 4 half notches down,
  then 4 whole notches up. The opposite signs tell the phases apart. GLFW must
  report `4x-1 8x0.25 4x0.5 4x-1`, all from a wheel. With the seat bound below
  version 8, mutter rounds the fine steps to whole notches and the run fails
  with `4x1` in the middle.
- **keys**: `hello` arrives through the char callback.
- **swipe**: each two-finger scroll is a touchpad scroll that begins, changes
  and ends.
- **pinch**: two fingers spread from 300 to 700 pad units apart, then close
  from 700 to 300. Each pinch must begin, change and end, with every step
  above 1 on the way out and below 1 on the way in. The probe runs with
  `WAYLAND_DEBUG=client`, and `checkpinch.awk` compares the product of each
  pinch's steps with the scale of the protocol's last update, which is
  relative to the start of the pinch. They must agree to 1e-9. Under GNOME 50
  the two pinches came to 2.109375 and 0.449219.
- **pinchcancel**: a third finger lands halfway through a spread. libinput
  cancels the pinch, the compositor sends its end with `cancelled` set, and
  GLFW must report `GLFW_GESTURE_PHASE_CANCELLED`.

## Traps

- **A new uinput device's first input can go nowhere.** So every check asks
  for something to arrive, never for something to be missing. `wheel` puts
  whole notches on the same device in the same run as a control, and the
  pinch checks compare against what the protocol log says the compositor
  sent.
- **The pointer must be over the probe.** The probe opens maximized for that.
  A one-finger stroke to the top-left corner opens GNOME's Activities over it.
- **A Mac trackpad passed into a Parallels VM is a wheel in the guest, not a
  touchpad.** It can't stand in for the virtual touchpad.
