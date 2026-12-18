# chaosrack-cx

The flows of [chaosrack](https://github.com/0magnet/chaosrack) in
[CX](https://github.com/skycoin/skycoin-cx), for the browser.

- `lorenz`, `rossler`, `thomas` and `aizawa` are the fields of chaosrack's
  Lorenz, Rössler, Thomas and Aizawa flows in f32, with its parameters
  (`pkg/dynamics`).
- `flow` steps a flow by number with a classical Runge-Kutta step in f64, as
  chaosrack's `RK4` of `trajectory.go` steps its float32 classics, from the
  flow's initial condition and step size.
- `trail` keeps the newest 3000 points in a ring and lays them out oldest
  first for a `LINE_STRIP` of f32 vertices.
- `main.cx` draws the trail through a GLSL cosine colormap that fades with
  age, turns it by dragging, fits the camera to the trail of each flow, and
  draws four knobs as GL quads with their values in seven-segment line digits
  (`segment`): sigma, rho, beta and the Takens delay.
- `microphone` reads the microphone of the page through `sys/js`:
  getUserMedia and an AnalyserNode whose time domain data is each frame's
  samples as `[]f32`.
- `takens` embeds those samples by delay, scaled to their peak, the point
  (s(t), s(t - delay), s(t - 2 delay)), which M shows in place of the flow.

## Play

Open the [CX playground](https://skycoin.github.io/skycoin-cx-playground/),
pick `chaosrack` from the Games group of the example list and press Run.
Keys 1 to 4 pick Lorenz, Rössler, Thomas or Aizawa. Drag the picture to turn
it. Drag a knob up or down to change its value. Press M for the Takens
embedding of the microphone, which asks the browser for the microphone, and
M again for the flow. R clears the trail.

The playground keeps a copy in `examples/games/chaosrack`. It needs the cx of
the playground, which is built for js/wasm with the `cxfx` tag and runs
programs with `--enable=js,graphics`. A desktop cx has no `sys/js`, so only
the flow packages and their tests run there.

## The integrator matches chaosrack

```
tests/flow-compare.sh path/to/cx
```

runs 20000 steps of each flow from chaosrack's initial condition with its
default parameters and step size in CX and in chaosrack's Go
(`tests/flowreference`), and compares every coordinate as printed with the
shortest round trip digits. All 60000 of each flow are the same. The test
runs on the old loop, which the auto executor picks. `cx --executor vm`
refuses it, since the vm has no `f32.sin` for Thomas.
