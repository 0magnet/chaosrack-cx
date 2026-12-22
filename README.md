# chaosrack-cx

Models of [chaosrack](https://github.com/0magnet/chaosrack) in
[CX](https://github.com/skycoin/skycoin-cx), for the browser.

Demo: <https://0magnet.github.io/chaosrack-cx/> runs main as soon as the page
loads. `.github/workflows/pages.yml` builds it from the
[playground's](https://github.com/skycoin/skycoin-cx-playground) cx host
`web/cmd/cx` with `-tags cxfx`, pinned at playground commit `82e9600d167d`
(skycoin-cx `5c8c4ee8d047`), and serves it with its loader (`jsfs.js`, `fsbridge.js`, `proc.js`,
`wasm_exec.js`), `web/index.html` and the program's sources. cx runs with
`--enable=file,clock,random,js,graphics`. The deployed `build.txt` names the
commits and the cx.wasm's sha256.

- `lorenz`, `rossler`, `thomas` and `aizawa` are the fields of chaosrack's
  Lorenz, Rössler, Thomas and Aizawa flows in f32, with its parameters
  (`pkg/dynamics`).
- `flow` steps a flow by number with a classical Runge-Kutta step in f64, as
  chaosrack's `RK4` of `trajectory.go` steps its float32 classics, from the
  flow's initial condition and step size. The tests compare it with
  chaosrack, and the program steps a flow with it where the page cannot
  integrate on the GPU.
- `gpuflow` integrates the four flows on the GPU in f32, with the same
  fields, parameters, step sizes, initial conditions and Runge-Kutta step.
  Each frame is a fresh run of TRAIL points continuing from the last run,
  as chaosrack's page draws a flow. The run is cut into blocks of about
  the square root of its length. A fragment pass writes the state at the
  start of each block to a float texture, a second writes every point of
  the run from its block's start to another, and the vertex shader of the
  draw reads them with `texelFetch`. The state the next run starts from
  stays on the GPU. A third pass writes the box and the mean step length
  of the run that the camera is fitted to. It needs float color buffers,
  which `gl.Init` enables in the browser (EXT_color_buffer_float of
  WebGL2), and it makes no `sys/js` call.
- `henon` and `clifford` are chaosrack's Hénon and Clifford maps of the
  plane in f64 with its parameters, and `planemap` iterates them by number
  from chaosrack's seed, 200 iterates past the initial condition, starting
  again where an orbit leaves the bounds.
- `catalog` is what the model selector offers: each model's name and the
  parameters its knobs turn, with chaosrack's ranges in `constants.cx`.
- `trail` keeps the newest points in a ring whose floats go to the GPU as
  they are, drawn as `POINTS` for a map, or as two `LINE_STRIP`s for a
  flow stepped on the CPU, whose shader works out each point's age from
  its slot.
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
  along the bottom. A flow's run advances by its steps a frame times the
  frame's length over a 60 Hz frame, at most 6 after a pause, as
  chaosrack's frameScale turns the model. A map adds new iterates for at
  most 6 ms a frame once its ring is full, as chaosrack's generateMap
  does (`mapBudgetMS`). A flow's run on the GPU
  advances at most a run a frame, since it starts from a point of the last
  run, so a slow frame loses ground rather than take longer.

## Play

Open the [CX playground](https://skycoin.github.io/skycoin-cx-playground/),
pick `chaosrack` from the Games group of the example list and press Run.

- Click a button along the top to pick a model: Lorenz, Rössler, Thomas,
  Aizawa, Hénon, Clifford, Takens or Polar. Keys 1 to 6 pick the flows
  and the maps. A flow is drawn as a fresh run of TRAIL points each
  frame, 20000 by default as chaosrack's Trail, continuing from where the
  last run started by a run's length a 60 Hz frame, so the figure is
  redrawn by the motion along it. TRAIL is the last knob of each flow,
  from 1000 to 500000 in steps of 1000. A map is drawn as the newest 12000
  points of its orbit, as many more a frame as 6 ms allow, face on, and a change of
  its parameters starts the orbit again.
- Drag a knob up or right to raise its value and down or left to lower it,
  a tenth as fast with Shift held, as in chaosrack. The wheel over a knob
  steps its last digit, or 1000 for TRAIL, and Ctrl and a click set it back
  to its default. A flow's knobs are its step size, its parameters and
  TRAIL.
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
- R clears the trail, and starts a flow on the GPU again from its initial
  condition.
- The model and the knobs are kept in the page's localStorage and set
  again on the next run.

The playground keeps a copy in `examples/games/chaosrack`, which
`tests/playground-compare.sh PLAYGROUND` compares with this repository. The
Playground copy workflow runs it once a day and by hand. The program needs the cx of
the playground, which is built for js/wasm with the `cxfx` tag and runs
programs with `--enable=js,graphics`. A desktop cx has no `sys/js`, so only
the flow packages and their tests run there.

## The models are generated from chaosrack

```
go -C tools run ./modelgenerate
```

writes the six packages of the flows and maps, `catalog/constants.cx` with
their knobs, `gpuflow/field.cx` with the fields in GLSL, and
[PORTED.md](PORTED.md), which lists the models that are ported and those that
are not. It reads the Go of the chaosrack that `tests/flowreference/go.mod`
pins, translates the functions of `pkg/dynamics` from their syntax tree, and
stops with the file and line at anything it has no form for. `-check` writes
nothing and fails where a file differs, and `-source DIR` reads another
chaosrack. The initial conditions, the integrator, `takens` and the polar
embedding are written by hand.

The Check workflow runs `-check` and the comparisons below, but for the
GPU's, on every push and pull request. A daily commit moves the pin to the
newest chaosrack, so a change of a model there fails that commit's run. Run
the generator, and commit what it writes.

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

```
tests/gpu-compare.sh output.txt
```

compares what `tests/gpu-compare.cx` prints, run in the browser as the demo
runs main.cx with `gpuflow` and the flow packages, with chaosrack's Go. The
GPU steps in f32 and chaosrack in f64, so the two part in time on a chaotic
flow. The first 100 steps, two runs of 50, must stay within 1e-4 of the
reference, relative where a coordinate is over 1, and the box of 180000
steps after the first 20000 must lie within 3% of the reference's extent of
the same steps. On an Intel HD 4000 the steps stay within 2.8e-7 for
Lorenz, 1.7e-7 for Rössler, 3.6e-5 for Thomas, whose GLSL sin is not
correctly rounded, and 3.1e-7 for Aizawa. The boxes are within 1.2%, 0.14%,
0.01% and 0.06%.

## Compared with chaosrack

Measured on 2026-12-18. The CX side is chaosrack-cx `a95766e`, run by the
cx.wasm of playground `b3879a0` (skycoin-cx `b02156be`). The row marked
before the GPU rewrite is chaosrack-cx `dcd2422`, run by playground
`f6783ac`, from an earlier set of runs. The chaosrack side is its
canvas-only build at `c862b2e` (`make canvas-wasm`, `cmd/chaosrack-canvas`)
in both sets.

Both ran in headless Brave on the GPU (Intel HD 4000 through ANGLE,
`gl-egl`), with a 900x700 canvas at one device pixel a CSS pixel, and the
pages came from a local server. Each figure is the median of 3 runs, each
started with the load average under 4. A run measures 30 s, starting 10 s
after the first frame.

A frame is an animation frame in which the page made a WebGL draw call.
CPU is the main thread's task time per frame, from the DevTools
performance metrics (`TaskDuration` in thread ticks). Both sides use RK4
with sigma 10, rho 28, beta 2.7 and dt 0.005. For the matched Lorenz rows,
chaosrack has Trail 3000 and Speed 0, so it integrates a new run of 3000
points each scene. The CX copy sets `stepsPerFrame` to 3000 and
`trailCapacity` to 3000, so its ring of 3000 is refilled each frame too.
CX as shipped steps 6 a frame into a ring of 20000.

| Run | Side | fps (range) | Frame median | Frame p95 | CPU per frame |
|---|---|---|---|---|---|
| Lorenz, matched | chaosrack | 48.0 (47.7 to 49.3) | 17.8 ms | 33.7 ms | 11.7 ms |
| Lorenz, matched | CX `a95766e` | 1.07 (1.03 to 1.13) | 908 ms | 1266 ms | 915 ms |
| Lorenz, matched | CX `dcd2422`, before the GPU rewrite | 1.0 (0.8 to 1.0) | 971 ms | 1158 ms | 962 ms |
| Lorenz, as shipped | CX `a95766e` | 60.1 (60.0 to 60.1) | 16.7 ms | 17.7 ms | 4.3 ms |
| Lorenz, as shipped | CX `dcd2422`, before the GPU rewrite | 8.4 (8.1 to 8.4) | 121 ms | 154 ms | 119 ms |
| Takens, 220 Hz sine | chaosrack | 27.9 (27.3 to 28.3) | 30.8 ms | 120 ms | 35.5 ms |
| Takens, 220 Hz sine | CX `a95766e` | 60.1 (60.0 to 60.1) | 16.7 ms | 17.2 ms | 2.4 ms |
| Takens, 220 Hz sine | CX `dcd2422`, before the GPU rewrite | 8.5 (8.4 to 8.7) | 116 ms | 132 ms | 117 ms |

| | chaosrack | CX `a95766e` | CX `dcd2422` |
|---|---|---|---|
| wasm | 57,440,821 bytes, 14.7 MB gzipped | cx.wasm 32,563,068 bytes, 7.7 MB gzipped, and the sources | cx.wasm 32,096,790 bytes, 7.6 MB gzipped |
| First frame after navigation, median | 9.3 s | 2.8 s (2.1 s matched) | 1.0 s (2.5 s matched) |

CX now holds 60 fps, the display's rate, as shipped and for Takens. The
matched row is still about 1 fps because its 3000 RK4 steps a frame run in
the CX interpreter, while chaosrack runs them in Go.

### On the vm executor

Measured on 2026-12-19 on the same machine and Brave, with the cx.wasm of
playground `82e9600` (skycoin-cx `5c8c4ee8`). Since skycoin-cx `f6fa07df`
the vm runs the gl, glfw and js calls, so the whole program runs on vm. It
starts with `--executor=vm`, which refuses a program it cannot lower, and
`auto` measures the same. Each figure is the median of 3 runs, 5 for
Thomas and Aizawa, with a 30 s window 10 s after the first frame and the
load average between 0.9 and 4.6 (6.3 for one Aizawa run).

| Run | fps | Frame median | CPU per frame |
|---|---|---|---|
| Lorenz on the CPU, 3000 steps a frame into a ring of 3000, old loop | 1.17 | 867 ms | 857 ms |
| The same on vm | 13.1 | 83.3 ms | 75.9 ms |
| The same on auto | 13.1 | 83.3 ms | 76.0 ms |
| Lorenz on the GPU as shipped, TRAIL 20000 | 60.1 | 16.7 ms | 1.8 ms |
| Lorenz on the GPU, TRAIL 3000 | 60.1 | 16.7 ms | 1.9 ms |
| Lorenz on the GPU, TRAIL 200000 | 8.10 | 117 ms | 1.9 ms |
| Lorenz on the GPU, TRAIL 500000 | 2.63 | 367 ms | 2.1 ms |
| Thomas on the GPU, TRAIL 200000 | 7.77 | 133 ms | 1.9 ms |
| Aizawa on the GPU, TRAIL 200000 | 4.83 | 200 ms | 2.0 ms |
| Hénon, iterates for 6 ms a frame | 60.0 | 16.7 ms | 8.0 ms |
| Clifford, iterates for 6 ms a frame | 60.1 | 16.7 ms | 8.1 ms |

The vm steps the flow on the CPU about 11 times as fast as the old loop. A
map's iterate costs about 8 µs, so a fixed 1200 a frame took 12.3 ms of CPU
and 12000 a frame dropped to 1.6 fps. That is why a map now iterates for a
time, as chaosrack does, in place of 120 a frame.

Transform feedback does not replace the textures. A prototype captured
both passes from vertex shaders into buffers, with the rasterizer off, and
drew the points from the buffer as an attribute. With the same shaders it
was slower wherever the GPU was the limit: 5.83 against 8.10 fps for
Lorenz at TRAIL 200000, 1.67 against 2.63 at 500000, 6.97 against 7.77 for
Thomas and 3.37 against 4.83 for Aizawa. It also took 10 to 18 times the
CPU per frame, and its first frame came about 2 s later. It was not
simpler either. `gl.TexImage2D` takes only `[]ui32` data, so the fit moved
to the CPU through `gl.GetBufferSubData`, and the start of each run is
read through an attribute with a divisor.

The CX tone is a 220 Hz OscillatorNode in place of getUserMedia, as in the
playground's browser test. chaosrack takes no microphone, so its page
pushes a 220 Hz sine into `chaosrackAudioIn` every 20 ms with Takens tau at
12. chaosrack draws more frames than its scenes, at most 30 a second,
since a change of the panel also draws.

![Lorenz matched, CX a95766e left and chaosrack right, 10 s after the first frame](docs/compare/lorenz.png)

![Takens of a 220 Hz sine, CX a95766e left and chaosrack right](docs/compare/takens.png)

Checked at `a95766e` in screenshots, by driving the page:

- The model is coloured red to blue along z on black, as chaosrack's
  default gradient.
- It turns on its own about the vertical axis.
- The wheel over the picture zooms in, and 0 sets the zoom back.
- A knob turns about ten times finer with Shift, a notch of the wheel over
  it steps it, and Ctrl+click sets it back to its default. Its value is in
  red digits.
- The model has its own pane between the buttons and the knobs.

Still different:

- Layout. chaosrack draws its whole rack panel on the canvas, with the model
  in a 900x245 pane at the top. CX has one row of model buttons and the
  knobs of the model only.
- Takens. chaosrack smooths between samples (Catmull-Rom), draws with the
  turbo map and counts tau in samples at 48 kHz. CX does none of these and
  counts tau at the AudioContext's rate.
- Update rate. chaosrack records the model at most 30 times a second. CX
  steps and draws it every frame.
- Start. chaosrack takes about 9 s to its first frame and CX about 3 s.
