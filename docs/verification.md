# What is verified, and how far

The package is not formally verified. Some laws are proved for every input of a stated finite set, and nothing is proved
outside those sets. Blood's `verify` package visits the states of a finite model; it cannot prove a statement about all `f64`
matrices of all sizes.

## Proved for every case

Tests named `proof: ...` run a law in every case of a finite set and pass only if `verify` reports `Proved`: every case was
visited and none failed. The first case that fails is printed. The `proving` package turns a law into such a model.

The entries are whole numbers, so determinants, ranks, traces and impulse responses are exact and settle what the right
answer is. Results that need rounding are compared within a tolerance written in the law.

| Package | Set | What holds |
|---|---|---|
| `dblas` | shapes, strides, offsets and options up to the sizes in each test name | products, triangular solves and updates match their definitions, read and write only their own elements |
| `dblas` | `dtrmm` and `dtrsm` in blocks of 1 to 4, for every option up to 7 x 7; and with their own blocks of 16, at orders around one, two and three blocks and around the largest crossover of 128, one matrix each | the same, exactly |
| `dblas` | edges of the `f64` range | complex division and norms do not overflow or lose accuracy |
| `dlapack` | every matrix of -1, 0, 1 up to 3 x 3, of 0, 1 at 4 x 3, 3 x 4 or 4 x 4, and 2 x 2 of size up to 4 | LU, QR, SVD, eigenvalues, ordered Schur forms |
| `dlapack` | LU and QR in blocks, at every block size and crossover to single columns that leaves a block: every matrix of -1, 0, 1 up to 3 x 3, of 0, 1 up to 3 x 5, 5 x 3 or 4 x 4, and symmetric 5 x 5 of 0, 1 | factors, pivots, the report of a zero pivot, forming and applying `Q` from either side; nothing outside the matrix is written |
| `dlapack` | `dgetrf`, `dgeqrf`, `dorgqr` and `dormqr` with their own blocks of 16 and crossovers of 32 for LU and 64 for QR: 36 shapes each around the first two sizes that add a block, one matrix each, with no zero column and with one in up to five places | the same |
| `dlapack` | Cholesky in blocks, at every block size and crossover that leaves a block: every symmetric matrix of -1, 0, 1 up to 4 x 4, and with 2 added to the diagonal; of 0, 1 at 5 x 5 with 1 or 2 added | succeeds for the positive definite, refuses when a leading minor is negative; factors; nothing outside the triangle is written |
| `dlapack` | `dpotrf` with its own blocks of 32, at orders around its crossovers of 64 (upper) and 192 (lower) and one block above them, one matrix each, positive definite and with a negative number in up to four places on the diagonal | the same |
| `dlapack` | every symmetric matrix of -1, 0, 1 up to 4 x 4, and 3 x 3 of size up to 2 | symmetric eigenvalues, Cholesky succeeds exactly for the positive definite |
| `dlapack` | every matrix of -1, 0, 1 up to 3 x 3 beside seven partners | generalized Schur forms and vectors |
| `dlapack` | pairs of small Schur forms | Sylvester equations are solved, or refused if singular |
| `controlsys` | every pair of models with one state, or one with none and one with two; delays up to 2 samples | series, parallel, feedback and append, by exact impulse responses |
| `controlsys` | every single-loop model with two states and entries -1, 0, 1, in both time domains | poles, stability, stabilizability, DC gain, responses, minimal order, transfer functions, H2 and H-infinity norms, balancing, LQR answers exactly when a stabilizing one exists |
| `controlsys` | the same models in continuous time, one sample time | holds and bilinear maps, there and back |
| `controlsys` | every 2 x 2 matrix of size up to 4 (up to 2 for placement) | Lyapunov equations and pole placement succeed exactly when they can |

## Tested, not proved

- Blocked inverses, `dlauum`, Hessenberg, tridiagonal and bidiagonal reduction, multishift QR, threaded products, and all larger
  sizes. Blocked LU, QR, Cholesky and triangular solves and products are proved with small blocks; with their own sizes, only at the shapes in the table.
- In `dlapack`: generalized Sylvester equations, complex LU, LU with complete pivoting, trapezoidal factors, reordering condition
  estimates and matrix norms on their own.
- Everything in `controlsys` that the table leaves out: time responses other than impulses, margins, H2 and H-infinity synthesis, PID tuning,
  identification, descriptor models, passivity, Pade and Thiran approximations, delays inside continuous models, extended
  Kalman filters.
- Badly scaled and nearly singular problems.

These have ordinary tests: worked examples, random models, and fixtures made with Go controlsys and gonum.

## Assumed

- The Blood compiler, its runtime, `std` mathematics and the `verify` package are right.
- `f64` arithmetic follows IEEE 754 on the machine used.
- The laws say what is wanted. The next section tests this.

## Do the proofs notice faults?

On 2026-12-26, 60 single-operator faults were planted at random, 20 in each package, in files the proofs cover. The proofs caught 54. The
ordinary tests caught 3 more, all in blocked LU and QR, which the proofs did not reach then. The other 3 do not make results
wrong: the size at which `dgemm_par` starts to share work, a needless scaling of a 1 x 1 block, and a value that is not used
for complex pairs. This is a sample, not a measure of every possible fault.

Blocked LU and QR were proved after that. On the same day, 184 faults were planted in the blocked code, one at a time: every place
where one of 26 kinds of change applied, such as `+` for `-`, `<` for `<=`, or the other side, triangle or transpose. The new
proofs caught 177. The older LU proofs catch 2 more, in the backward swaps that only solves use. The other 5 do not change results:
two send a matrix of exactly the crossover size past the shortcut for small ones, one runs an update of no columns, and two add to a
buffer that is still zero.

Triangular solves and products and Cholesky were blocked and proved next, on the same day. Of 226 faults planted in them in the same way,
with ten more kinds of change, the proofs caught 215. The other 11 do not change results: eight only choose another block size or
crossover, and three only reserve buffers that are not used.

## Known limits

- `dgecon` and `dpocon` estimate the reciprocal condition number as LAPACK does, and may call a matrix better conditioned than it is. For
  `[2 0 2; 0 2 0; 2 0 3]` `dpocon` gives 0.4 where the exact value is 0.08.
- `minimal_realization` compares responses at sampled frequencies, not at all of them.
