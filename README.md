# controlsys-blood

A port of [controlsys](https://github.com/PlantControl/controlsys) to [Blood](https://github.com/anomalyco/blood),
with the BLAS and LAPACK routines it needs written in pure Blood.

| Package | What it holds |
|---|---|
| `dblas` | BLAS routines missing from Blood's `blas` package, and a fast `dgemm` |
| `dlapack` | LAPACK routines ported from gonum |
| `controlsys` | State-space models with named signals, connections, block diagrams, exact delays and their Pade and Thiran approximations, poles, DC gain, frequency and time response, step metrics, conversion between continuous and discrete time, minimal and balanced reduction, transmission zeros, damping, H2 and H-infinity norms, gain, phase and disk margins, bandwidth, output covariance, Lyapunov equations, Gramians, LQR and pole placement |
| `example` | LQR for a cart with an inverted pendulum |

```sh
blood check && blood lint && blood test
```

Check the example against Go controlsys (needs access to that repository):

```sh
blood run example | (cd oracle && go run ./example)
```

LQR here is much shorter than in Go. It checks each answer and fails with a typed error rather than return one it
cannot vouch for, so it refuses some badly scaled or nearly unstabilizable problems that the Go version solves.

The goal is parity with Go controlsys. `System` holds exact delays at its inputs, at its outputs, between them and
inside it, and every connection keeps them exact. Stability, LQR, Gramians, `c2d` and `d2c` refuse
models with internal delays for now. Time responses with
delays in a loop use the method of steps, not an approximation.

Read [docs/porting.md](docs/porting.md) before porting a routine. The work plan is in Ergo: `ergo list`.
Blood is pre-alpha; this repo is developed against 0.0.19.
