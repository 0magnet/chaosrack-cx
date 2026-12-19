# chaosrack-cx

Models of [chaosrack](https://github.com/0magnet/chaosrack) in
[CX](https://github.com/skycoin/skycoin-cx), for the browser.

Demo: <https://0magnet.github.io/chaosrack-cx/> runs main as soon as the page
loads. `.github/workflows/pages.yml` builds it from the
[playground's](https://github.com/skycoin/skycoin-cx-playground) cx host
`web/cmd/cx` with `-tags cxfx`, pinned at playground commit `b3879a0bcbe3`
(skycoin-cx `b02156beafde`), and serves it with its loader (`jsfs.js`, `fsbridge.js`, `proc.js`,
`wasm_exec.js`), `web/index.html` and the program's sources. cx runs with
`--enable=file,clock,random,js,graphics`. The deployed `build.txt` names the
commits and the cx.wasm's sha256.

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
- `main.cx` draws the model in a pane of its own, red to blue along a
  coordinate, z by default as in chaosrack, or through a GLSL cosine
  colormap read at the age or the speed and faded with age. It turns the
  model on its own and by dragging, zooms it, fits the camera to the trail
  after a switch, and draws the panel as GL quads and lines: a button for
  each model along the top and a knob for each parameter of the model
  along the bottom.

## Play

Open the [CX playground](https://skycoin.github.io/skycoin-cx-playground/),
pick `chaosrack` from the Games group of the example list and press Run.

- Click a button along the top to pick a model: Lorenz, Rössler, Thomas,
  Aizawa, Hénon, Clifford, Takens or Polar. Keys 1 to 6 pick the flows
  and the maps. A flow is drawn as the newest 20000 points of its trail,
  chaosrack's default Trail, which fill in the first seconds after a
  switch. A map is drawn as the newest 12000 points of its orbit,
  120 more a frame, face on, and a change of its parameters starts the
  orbit again.
- Drag a knob up or right to raise its value and down or left to lower it,
  a tenth as fast with Shift held, as in chaosrack. The wheel over a knob
  steps its last digit, and Ctrl and a click set it back to its default. A
  flow's knobs are its step size and its parameters.
- The picture turns about y at 0.3 radians a second, as chaosrack's
  auto-rotate does, except a map, which stays face on. Drag it to turn it
  by hand. F fits the camera to the trail again. The wheel and + and -
  zoom in and out by a tenth a step, and 0 sets the zoom back.
- M picks the Takens embedding of the microphone and P its polar
  embedding, which ask the browser for the microphone, and the same key
  again goes back to the model before. Takens has knobs for the delay in
  samples and GAIN. Polar adds MAP, its radius map (0 tanh, 1 algebraic,
  2 decibels, 3 the sphere), and DRIVE, how hard the length is pushed into
  the map. A microphone is one channel, so chaosrack's Stereo embedding is
  not here.
- G turns the gradient the colors follow: x, y or z across the box the
  camera was fitted to, red to blue, or the age or the speed against twice
  its mean, which fade the older points. It starts at z.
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
shortest round trip digits. All 60000 of each flow are the same, on each
of the auto, old and vm executors (`cx --executor`).

```
tests/map-compare.sh path/to/cx
```

does the same for 20000 iterates of the Hénon and Clifford maps from
chaosrack's seed, against `MapPoints` of `pkg/dynamics`. All 40000
coordinates of each map are the same, on each executor too.

## Compared with chaosrack

Measured on 2026-12-18. The two sides are chaosrack-cx `dcd2422` (Lorenz
and Takens only, before the model selector) and chaosrack's canvas-only
build at `c862b2e` (`make canvas-wasm`, `cmd/chaosrack-canvas`). Both ran
in headless Brave on the GPU (Intel HD 4000 through ANGLE, `gl-egl`), with
a 900x700 canvas at one device pixel a CSS pixel. The pages came from a
local server. Each figure is the median of 3 runs, each started with the
load average under 4. A run measures 30 s, starting 10 s after the first
frame.

A frame is an animation frame in which the page made a WebGL draw call.
CPU is the main thread's task time per frame, from the DevTools
performance metrics (`TaskDuration` in thread ticks). Both sides use RK4
with sigma 10, rho 28, beta 2.7 and dt 0.005. For the matched Lorenz row,
chaosrack has Trail 3000 and Speed 0, so it integrates a new run of 3000
points each scene. The CX copy changes only `stepsPerFrame` from 6 to
3000, so its ring of 3000 is refilled each frame too.

| Run | Side | fps (range) | Frame median | Frame p95 | CPU per frame |
|---|---|---|---|---|---|
| Lorenz, matched | chaosrack | 48.0 (47.7 to 49.3) | 17.8 ms | 33.7 ms | 11.7 ms |
| Lorenz, matched | CX | 1.0 (0.8 to 1.0) | 971 ms | 1158 ms | 962 ms |
| Lorenz, CX as shipped (6 steps a frame) | CX | 8.4 (8.1 to 8.4) | 121 ms | 154 ms | 119 ms |
| Takens, 220 Hz sine | chaosrack | 27.9 (27.3 to 28.3) | 30.8 ms | 120 ms | 35.5 ms |
| Takens, 220 Hz sine | CX | 8.5 (8.4 to 8.7) | 116 ms | 132 ms | 117 ms |

| | chaosrack | CX |
|---|---|---|
| wasm | 57,440,821 bytes, 14.7 MB gzipped | cx.wasm 32,096,790 bytes, 7.6 MB gzipped, and the sources |
| First frame after navigation, median | 9.3 s | 1.0 s (2.5 s with 3000 steps in the first frame) |

The CX tone is a 220 Hz OscillatorNode in place of getUserMedia, as in the
playground's browser test. chaosrack takes no microphone, so its page
pushes a 220 Hz sine into `chaosrackAudioIn` every 20 ms with Takens tau at
12. chaosrack draws more frames than its scenes, at most 30 a second,
since a change of the panel also draws.

CX is slow here because a program that calls sys/gl runs on the old loop.
`--executor=vm` refuses it, with `opcode outside subset gl.CreateShader`.
Three short runs before the measured ones gave 14 to 16 fps for CX as
shipped over 5 s windows, under more load. That was not looked into.

![Lorenz, CX left and chaosrack right, 10 s after the first frame](docs/compare/lorenz.png)

![Takens of a 220 Hz sine, CX left and chaosrack right](docs/compare/takens.png)

What differed at those commits:

- Layout. chaosrack draws its whole rack panel on the canvas, with the model
  in a 900x245 pane at the top. CX gives the model the whole canvas and has
  four knobs.
- Colours. chaosrack's default is a red to blue gradient along model z with
  full opacity on black. CX used a cosine palette along the age, faded with
  age, on a blue black.
- Trail. chaosrack draws a new run of Trail points each scene (20000 by
  default). CX kept a ring of 3000 that grew by 6 steps a frame, so for the
  first seconds only the newest stretch shows.
- Rotation. chaosrack opens at a random pose and turns about y on its own at
  0.3 rad/s (AutoRotY times SpinPerUnit), and a drag turns it as a ball. CX
  opens at a fixed pose, does not turn on its own, and a drag sets yaw and
  pitch.
- Zoom. chaosrack fits the camera to the model and has +, - and 0 and the
  wheel. CX has a fixed scale about z = 25 and no zoom.
- Knobs. chaosrack has Shift for fine steps, the wheel and Ctrl+click to
  reset, with values in red LED digits. CX has a drag only, where up and
  right both raise the value.
- Takens. chaosrack fits the gain to the first window of audio and the
  camera to the figure, smooths between samples, uses the turbo map and
  turns. CX scaled to each frame's peak, and its figure ran past the canvas
  and through the knobs. chaosrack's tau counts samples at 48 kHz and CX's
  at the AudioContext's rate.
- Start. chaosrack takes about 9 s to its first frame and CX about 1 s.

No fixes were made for this comparison. Later commits changed some of the
CX side (the ring drawn from its own floats, colour by position or speed,
the camera fitted after a switch), and these numbers do not cover them.
