# chaosrack-cx

The Lorenz model of [chaosrack](https://github.com/0magnet/chaosrack) in
[CX](https://github.com/skycoin/skycoin-cx), for the browser.

- `lorenz` is the Lorenz field in f32 and a classical Runge-Kutta step in
  f64, as chaosrack steps it (`pkg/dynamics/lorenz.go` and `RK4` of
  `trajectory.go`).
- `trail` keeps the newest 3000 points in a ring and lays them out oldest
  first for a `LINE_STRIP` of f32 vertices.
- `main.cx` draws the trail through a GLSL cosine colormap that fades with
  age, turns it by dragging, and draws four knobs as GL quads with their
  values in seven-segment line digits (`segment`): sigma, rho, beta and the
  Takens delay.
- `microphone` reads the microphone of the page through `sys/js`:
  getUserMedia and an AnalyserNode whose time domain data is each frame's
  samples as `[]f32`.
- `takens` embeds those samples by delay, scaled to their peak, the point
  (s(t), s(t - delay), s(t - 2 delay)), which M shows in place of Lorenz.

## Play

Open the [CX playground](https://skycoin.github.io/skycoin-cx-playground/),
pick `chaosrack` from the Games group of the example list and press Run.
Drag the picture to turn it. Drag a knob up or down to change its value.
Press M for the Takens embedding of the microphone, which asks the browser
for the microphone, and M again for Lorenz. R clears the trail.

The playground keeps a copy in `examples/games/chaosrack`. It needs the cx of
the playground, which is built for js/wasm with the `cxfx` tag and runs
programs with `--enable=js,graphics`. A desktop cx has no `sys/js`, so only
the `lorenz` package and its test run there.

## The integrator matches chaosrack

```
tests/lorenz-compare.sh path/to/cx
```

runs 20000 steps from chaosrack's initial condition (0.1, 0.5, -0.6) with
sigma 10, rho 28, beta 2.7 and dt 0.005 in CX and in chaosrack's Go
(`tests/lorenzreference`), and compares every coordinate as printed with
the shortest round trip digits. All 60000 are the same, on the old loop
and on vm.
