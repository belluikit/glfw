#!/bin/sh
# run.sh SCENARIO: drive real input through a Wayland compositor into GLFW and
# check what the callbacks report. See README.md for the setup.
#
#   wheel   a high-resolution wheel in whole, quarter and half notches
#           (belluikit/glfw#17)
#   keys    five typed letters, which need the keymap the seat sent
#   swipe   two two-finger touchpad scrolls
#   pinch   a two-finger spread, then a close (belluikit/glfw#14)
#   pinchcancel
#           a spread that a third finger cancels halfway
#
# The probe and the injectors are built with a cache of their own, so a C
# change in the working tree is never masked by a cached build. The probe
# runs in the Wayland session named by WAYLAND_DISPLAY and XDG_RUNTIME_DIR
# (wayland-0 and /run/user/$UID by default); the injectors run under sudo -n.
set -eu

scenario=${1:?usage: run.sh wheel|keys|swipe|pinch|pinchcancel}
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'kill "$probe" 2>/dev/null || true; rm -rf "$work"' EXIT
probe=

echo "building in $work"
(cd "$here" && GOCACHE="$work/cache" go build -o "$work/" ./... 2>"$work/build.log") || {
  cat "$work/build.log" >&2
  exit 1
}

# The pinch checks read what the compositor sent from the protocol log.
env -u DISPLAY WAYLAND_DEBUG=client \
  WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-wayland-0}" \
  XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}" \
  "$work/probe" 120 >"$work/probe.log" 2>"$work/probe.err" </dev/null &
probe=$!
sleep 2

case "$scenario" in
  wheel) sudo -n "$work/vwheel" 'full 4' 'quarter 8' 'half 4' 'full 4' ;;
  keys)  sudo -n "$work/vkey" hello ;;
  swipe) sudo -n "$work/vtouchpad" 'swipe2 0 300 20' 'wait 500' 'swipe2 0 -300 20' ;;
  pinch) sudo -n "$work/vtouchpad" 'pinch2 300 700 25' 'wait 600' 'pinch2 700 300 25' ;;
  pinchcancel) sudo -n "$work/vtouchpad" 'pinch3 300 700 30' ;;
  *) echo "unknown scenario $scenario" >&2; exit 2 ;;
esac
sleep 1
kill "$probe" 2>/dev/null || true
wait "$probe" 2>/dev/null || true

echo "== probe log"
cat "$work/probe.log"
grep -q '^probe ready' "$work/probe.log" || {
  echo "FAIL $scenario: the probe never got ready" >&2
  grep -v '^\[' "$work/probe.err" | tail -20 >&2
  exit 1
}

# Each check folds the log into one line and compares it with what the
# scenario must produce.
case "$scenario" in
  wheel)
    got=$(awk '/^scroll/ { sub(/^y=/, "", $4); printf "%s/%s ", $4, $5 }' "$work/probe.log" |
      awk '{ for (i = 1; i <= NF; i++) { if ($i == p) n++; else { if (p != "") printf "%dx%s ", n, p; p = $i; n = 1 } } if (p != "") printf "%dx%s", n, p }')
    want='4x-1/src=1 8x0.25/src=1 4x0.5/src=1 4x-1/src=1'
    ;;
  keys)
    got=$(awk '/^char/ { gsub(/\x27/, "", $3); printf "%s", $3 }' "$work/probe.log")
    want=hello
    ;;
  swipe)
    got=$(awk '/^scroll/ { print $5, $6 }' "$work/probe.log" | uniq -c | awk '{ printf "%s%s:%s ", ($1 > 1 ? "n" : "1"), "", $2 "/" $3 }' | sed 's/ $//')
    want='1:src=2/phase=1 n:src=2/phase=2 1:src=2/phase=3 1:src=2/phase=1 n:src=2/phase=2 1:src=2/phase=3'
    ;;
  pinch | pinchcancel)
    echo "== pinches against the protocol"
    status=0
    awk -f "$here/checkpinch.awk" "$work/probe.log" "$work/probe.err" >"$work/pinch.txt" || status=$?
    cat "$work/pinch.txt"
    if [ "$status" -ne 0 ]; then
      echo "FAIL $scenario: a pinch differs from what the compositor sent"
      exit 1
    fi
    # Each pinch as the way its steps went (up, down, mixed or none) and how
    # it ended
    got=$(awk '/^pinch [0-9]+:/ {
        up = $5; sub(/\(/, "", up); down = $7
        dir = (up > 0 && down == 0) ? "up" : (down > 0 && up == 0) ? "down" : (up + down == 0) ? "none" : "mixed"
        how = $13; sub(/,$/, "", how)
        printf "%s%s/%s", (n++ ? " " : ""), dir, how }' "$work/pinch.txt")
    if [ "$scenario" = pinch ]; then want='up/ended down/ended'; else want='up/cancelled'; fi
    ;;
esac

if [ "$got" = "$want" ]; then
  echo "PASS $scenario: $got"
else
  echo "FAIL $scenario:"
  echo "  got  $got"
  echo "  want $want"
  exit 1
fi
