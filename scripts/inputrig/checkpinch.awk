# checkpinch.awk probe.log wayland-debug.log: checks each pinch the probe
# logged against what the compositor sent (belluikit/glfw#14).
#
# For each pinch, the product of the callback's changed steps must equal the
# scale of the protocol's last update, which is relative to the start of the
# pinch; the pinch must end as ended or cancelled as the protocol's end says.
# Prints one line per pinch and "pinches N", and exits 1 on a mismatch.

FNR == 1 { file++ }

# The probe: pinch t=... scale=S phase=P
file == 1 && /^pinch / {
    scale = $3; sub(/^scale=/, "", scale)
    phase = $4; sub(/^phase=/, "", phase)
    if (phase == 1) { n++; product[n] = 1; steps[n] = 0; up[n] = 0; down[n] = 0 }
    else if (phase == 2) {
        product[n] *= scale; steps[n]++
        if (scale > 1) up[n]++; else if (scale < 1) down[n]++
    }
    else if (phase == 3) how[n] = "ended"
    else if (phase == 4) how[n] = "cancelled"
}

# The protocol: zwp_pointer_gesture_pinch_v1#N.update(time, dx, dy, scale, rotation)
file == 2 && /zwp_pointer_gesture_pinch_v1#[0-9]+\.begin\(/ { m++; final[m] = 1 }
file == 2 && /zwp_pointer_gesture_pinch_v1#[0-9]+\.update\(/ {
    args = $0; sub(/.*\.update\(/, "", args); sub(/\).*/, "", args)
    split(args, a, ", "); final[m] = a[4]
}
file == 2 && /zwp_pointer_gesture_pinch_v1#[0-9]+\.end\(/ {
    args = $0; sub(/.*\.end\(/, "", args); sub(/\).*/, "", args)
    split(args, a, ", "); sent[m] = (a[3] == 1) ? "cancelled" : "ended"
}

END {
    bad = 0
    if (n != m) { printf "probe saw %d pinches, the protocol %d\n", n, m; bad = 1 }
    for (i = 1; i <= n; i++) {
        d = product[i] / final[i] - 1; if (d < 0) d = -d
        ok = (d < 1e-9 && how[i] == sent[i])
        printf "pinch %d: %d steps (%d up, %d down), product %.6f, protocol %.6f, %s (protocol %s)%s\n",
            i, steps[i], up[i], down[i], product[i], final[i], how[i], sent[i], ok ? "" : "  MISMATCH"
        if (!ok) bad = 1
    }
    printf "pinches %d\n", n
    exit bad
}
