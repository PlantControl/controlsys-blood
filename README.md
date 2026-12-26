# controlsys-blood

A port of [controlsys](https://github.com/PlantControl/controlsys) to [Blood](https://github.com/anomalyco/blood),
with the BLAS and LAPACK routines it needs written in pure Blood.

| Package | What it holds |
|---|---|
| `dblas` | BLAS routines missing from Blood's `blas` package, and a fast `dgemm` |
| `dlapack` | LAPACK routines ported from gonum |
| `controlsys` | State-space models, transfer functions, zero-pole-gain models, measured frequency responses and descriptor models with delays, all with named signals, model arrays, assembly from physical parts, connections and block diagrams of ordinary and descriptor models, exact delays and their Pade and Thiran approximations, poles, DC gain, frequency and time response, test signals, step metrics, conversion between continuous and discrete time by holds, bilinear maps, matched poles and least-squares fits, minimal, balanced and modal reduction, splits by stability and speed, modal and companion forms, state scaling, transmission zeros, damping, H2 and H-infinity norms, gain, phase and disk margins, bandwidth, Nyquist counts, root loci, passivity over a grid, spectral factors, output covariance, Lyapunov equations, Gramians, Riccati equations, with a matrix before the derivative too, LQR in both time domains with integral action, Kalman filters, estimators, LQG, H2, H-infinity and mixed-sensitivity synthesis, PID controllers and their tuning from models, with delays inside too, or measured responses, Smith predictors, tunable controllers with goals and searches over their parameters, pole placement, and models from impulse responses, frequency-response estimates, process and state-space models from records, linearization, extended Kalman filters, and random test models |
| `proving` | For tests only: runs a law in every case of a finite set, with Blood's `verify` |
| `example` | LQR for a cart with an inverted pendulum |

```sh
blood check && blood lint && blood test
```

[What is verified, and how far](docs/verification.md).

Check the example against Go controlsys (needs access to that repository):

```sh
blood run example | (cd oracle && go run ./example)
```

The Riccati solvers are much shorter than in Go. They check each answer in twice the usual precision and fail with a
typed error rather than return one they cannot vouch for.

The goal is parity with Go controlsys. `System` holds exact delays at its inputs, at its outputs, between them and
inside it, and every connection keeps them exact. Stability, margins and peak gains of loops with delays are certified
between frequencies, not read off a grid. LQR, Gramians and the H2 norm refuse continuous models with delays in a loop, as
Go does. Time responses with delays in a loop use the method of steps, not an approximation.

Read [docs/porting.md](docs/porting.md) before porting a routine. The work plan is in Ergo: `ergo list`.
Blood is pre-alpha; this repo is developed against 0.0.23.
