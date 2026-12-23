# controlsys-blood

A port of [controlsys](https://github.com/PlantControl/controlsys) to [Blood](https://github.com/anomalyco/blood),
with the BLAS and LAPACK routines it needs written in pure Blood.

| Package | What it holds |
|---|---|
| `dblas` | BLAS routines missing from Blood's `blas` package, and a fast `dgemm` |
| `dlapack` | LAPACK routines ported from gonum |
| `controlsys` | State-space models, connections, poles, DC gain, discretization, Lyapunov equations, Gramians and LQR |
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

The goal is parity with Go controlsys, including exact input, output and internal delays. `System` carries input,
output and path delays; operations whose exact result needs a delay inside the model fail until internal delays are
ported.

Read [docs/porting.md](docs/porting.md) before porting a routine. The work plan is in Ergo: `ergo list`.
Blood is pre-alpha; this repo is developed against 0.0.19.
