# chaosrack-cx

Models of [chaosrack](https://github.com/0magnet/chaosrack) in
[CX](https://github.com/skycoin/skycoin-cx), for the browser.

- `lorenz`, `rossler`, `thomas` and `aizawa` are the fields of chaosrack's
  Lorenz, Rössler, Thomas and Aizawa flows in f32, with its parameters
  (`pkg/dynamics`).
- `flow` steps a flow by number with a classical Runge-Kutta step in f64, as
  chaosrack's `RK4` of `trajectory.go` steps its float32 classics, from the
  flow's initial condition and step size.
- `henon` and `clifford` are chaosrack's Hénon and Clifford maps of the
  plane in f64 with its parameters, and `planemap` iterates them by number
  from chaosrack's seed, 200 iterates past the initial condition, starting
  again where an orbit leaves the bounds.
- `catalog` is what the model selector offers: each model's name and the
  parameters its knobs turn, with chaosrack's ranges.
- `trail` keeps the newest points in a ring whose floats go to the GPU as
  they are, drawn as two `LINE_STRIP`s, or as `POINTS` for a map, whose
  shader works out each point's age from its slot.
- `segment` draws numbers in seven-segment digits and names in stroke
  letters, as GL lines.
- `microphone` reads the microphone of the page through `sys/js`:
  getUserMedia and an AnalyserNode whose time domain data is each frame's
  samples as `[]f32`.
- `storage` keeps lists of numbers in the page's localStorage through
  `sys/js` as JSON arrays. The program keeps the model and every knob under
  `chaosrack-cx.settings` when a model is picked or a knob let go, and sets
  them again when it starts. A model of the microphone is not picked again
  at the start, since the page asks for the microphone only after a key or a
  click.
- `takens` is the CPU's part of the delay embeddings of those samples, the
  point (s(t), s(t - delay), s(t - 2 delay)), and of their polar form, which
  bends the length of each point by one of chaosrack's four radius maps and
  keeps its direction. The GPU builds the points from the samples. A sample
  of 1 is GAIN world units, and the camera is fitted at chaosrack's GAIN of
  10, so GAIN past it magnifies the figure. chaosrack's Catmull-Rom
  smoothing between samples is not ported.
- `main.cx` draws the model through a GLSL cosine colormap read at the
  age, a coordinate or the speed and faded with age, turns it by dragging,
  fits the camera to the trail after a switch, and draws the panel as GL
  quads and lines: a button for each model along the top and a knob for
  each parameter of the model along the bottom.

## Play

Open the [CX playground](https://skycoin.github.io/skycoin-cx-playground/),
pick `chaosrack` from the Games group of the example list and press Run.

- Click a button along the top to pick a model: Lorenz, Rössler, Thomas,
  Aizawa, Hénon, Clifford, Takens or Polar. Keys 1 to 6 pick the flows
  and the maps. A map is drawn as the newest 12000 points of its orbit,
  120 more a frame, face on, and a change of its parameters starts the
  orbit again.
- Drag a knob up or down to change its value. A flow's knobs are its step
  size and its parameters.
- Drag the picture to turn it. F fits the camera to the trail again.
- M picks the Takens embedding of the microphone and P its polar
  embedding, which ask the browser for the microphone, and the same key
  again goes back to the model before. Takens has knobs for the delay in
  samples and GAIN. Polar adds MAP, its radius map (0 tanh, 1 algebraic,
  2 decibels, 3 the sphere), and DRIVE, how hard the length is pushed into
  the map. A microphone is one channel, so chaosrack's Stereo embedding is
  not here.
- G turns the gradient the colors follow: the age, x, y or z across the
  box the camera was fitted to, or the speed against twice its mean. The
  age always fades the older points.
- R clears the trail.
- The model and the knobs are kept in the page's localStorage and set
  again on the next run.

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

```
tests/map-compare.sh path/to/cx
```

does the same for 20000 iterates of the Hénon and Clifford maps from
chaosrack's seed, against `MapPoints` of `pkg/dynamics`. All 40000
coordinates of each map are the same.
