# controlsys-blood

A port of [controlsys](https://github.com/PlantControl/controlsys) to [Blood](https://github.com/anomalyco/blood),
with the BLAS and LAPACK routines it needs written in pure Blood.

| Package | What it holds |
|---|---|
| `dblas` | BLAS routines missing from Blood's `blas` package, and a fast `dgemm` |
| `dlapack` | LAPACK routines ported from gonum |

```sh
blood check && blood lint && blood test
```

Read [docs/porting.md](docs/porting.md) before porting a routine. The work plan is in Ergo: `ergo list`.
Blood is pre-alpha; this repo is developed against 0.0.19.
