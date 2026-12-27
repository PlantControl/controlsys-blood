# What is verified, and how far

The package is not formally verified. Some laws are proved for every input of a stated finite set, and nothing is proved
outside those sets. Blood's `verify` package visits the states of a finite model; it cannot prove a statement about all `f64`
matrices of all sizes.

## Proved for every case

Tests named `proof: ...` run a law in every case of a finite set and pass only if `verify` reports `Proved`: every case was
visited and none failed. The first case that fails is printed. The `proving` package turns a law into such a model.

The entries are whole numbers, so determinants, ranks, traces and impulse responses are exact and settle what the right
answer is. Results that need rounding are compared within a tolerance written in the law. In proofs that take long, a model `(A, B, C, D)`
and its copy `(A, -B, -C, D)` count as one.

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
| `dlapack` | pairs of small Schur forms, one of order up to 2, beside four kinds of triangle | generalized Sylvester equations are solved, or refused if singular |
| `dlapack` | complex 2 x 2 matrices with parts of -1, 0, 1, and 3 x 3, 2 x 3 and 3 x 2 of 0, 1, i, -1 - i | complex LU, and its solves in every form |
| `dlapack` | every matrix of -1, 0, 1 up to 3 x 3, 2 x 2 of size up to 4 | LU with complete pivoting, every norm |
| `dlapack` | every triangle of order 3 with whole numbers -1 to 2, at four scales; 96 up to order 150 | inverses, solves that must not overflow, condition estimates, products by blocks |
| `dlapack` | trapezoids up to 3 x 4, vectors up to order 4, pairs of blocks up to order 2 | reflectors of RZ and RQ factorizations, reordering condition estimates, growing singular value estimates |
| `dlapack` | numbers from 2^-1074 to 2^1020 | sums of squares and division by a number without an inverse |
| `controlsys` | every pair of models with one state, or one with none and one with two; delays up to 2 samples | series, parallel, feedback and append, by exact impulse responses |
| `controlsys` | every single-loop model with two states and entries -1, 0, 1, in both time domains, and the discrete ones again with half of `A` (59049 models) | poles, stability, stabilizability, DC gain, responses, minimal order, transfer functions, zeros, damping, H2 and H-infinity norms, balancing |
| `controlsys` | the same models | every gain, phase and delay margin, and no other; bandwidth; disk margins; Nyquist counts; root loci; sensitivities; passivity on a grid |
| `controlsys` | the same models | LQR with a cross weight, LQR with integral action and Kalman filters with correlated noise: found exactly when there is an answer, and it solves its equation with the right gain and a stable loop |
| `controlsys` | the same models | LQG and H2 designs reach the least cost there can be; estimators, regulators and LQG controllers that track have the response their equations say; designs for samples of a continuous model count the cost and noise between them |
| `controlsys` | the same models | staircase, modal and companion forms, changes of states, splitting by poles, truncation, balanced reduction within its error bound, delays as states, Smith predictors, weighted plants |
| `controlsys` | the same models in continuous time, one or two sample times | holds, ramps, impulse, bilinear, warped and matched conversions, there and back; designs for samples |
| `controlsys` | the same models; every record of five samples from -2 to 2; 1440 sampled waves | step, impulse and free responses and held inputs, delayed or not; step metrics |
| `controlsys` | 1350 small plants with every kind of PID controller | `pidtune` gives the crossover, margin and stable loop it promises; P, I and PI are found exactly when there is one; without a crossover asked for, the loop is as sound as promised. 4320 PID controllers have the response of their formula |
| `controlsys` | the same models | star products, partial feedback and block diagrams; inverses; spectral factors; extended Kalman filters against the plain one; linearized functions of the second degree |
| `controlsys` | the same models with a singular matrix before the derivative (78732), or one that can be inverted | descriptor models: response, split, connections; LQR, Kalman filters, estimators and LQG |
| `controlsys` | 6561 measured 2 x 2 responses | series, parallel, feedback, largest gain, passivity |
| `controlsys` | 5120 plants with one state, in both time domains | H-infinity designs come within a few millionths of the least norm |
| `controlsys` | 12100 weights up to order 5; Pade filters up to order 10; Thiran filters up to 8 samples | gains at both ends and in between; all frequencies pass alike, and the delay is right near DC |
| `controlsys` | every pair of polynomials up to degree 2 and size 2; every 2 x 2 matrix of size up to 4 | polynomial arithmetic and roots, transfer functions in every form; matrix exponentials and logarithms |
| `controlsys` | every 2 x 2 matrix of size up to 4 (up to 2 for placement) | Lyapunov equations and pole placement succeed exactly when they can |

## Tested, not proved

- Hessenberg, tridiagonal and bidiagonal reduction, multishift QR, threaded products, and all larger
  sizes. Blocked LU, QR, Cholesky and triangular solves and products are proved with small blocks; with their own sizes, only at the shapes in the table.
- In `dlapack`: the condition estimates that go with reordered generalized Schur forms.
- In `controlsys`: delays inside descriptor models and longer chains of connections; measured responses at more than one frequency; arrays of models.
- `tune_pid`, `tune_loop` and identification from data. They search, and promise the best of what they tried, not the best there is. One
  search takes up to a second, so few cases could be run, and a law could only repeat the checks they make themselves.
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

The proofs added to `controlsys` and `dlapack` on 2026-12-27 were tested with 283 faults planted at random, one at a time, in the files they
cover. They caught 185. Most of the 98 others change only an estimate of an error, a shortcut, a starting point that is then corrected, a check of sizes, or a
comparison at an exact tie, but not every one was traced to the end. Known gaps among them: departure angles of root loci at multiple roots, the
grid of a wave up to a given time, and which of several sound answers the search in `pidtune` gives. The faults also showed that the first version had
almost no stable discrete models, and few cases with two inputs. Both were added.

## Known limits

- `dgecon` and `dpocon` estimate the reciprocal condition number as LAPACK does, and may call a matrix better conditioned than it is. For
  `[2 0 2; 0 2 0; 2 0 3]` `dpocon` gives 0.4 where the exact value is 0.08.
- `minimal_realization` compares responses at sampled frequencies, not at all of them.
- `all_margins` and `margin` fail with `AtPole` for a discrete loop with a pole at -1, though its margins exist. `pidtune` then says
  `Unattainable` for such plants, where a controller may exist.
- `all_margins` may report a gain margin of over 300 dB for a discrete loop, at a frequency where the response is 0.
- `step_info` with `.Automatic` may stop before a discrete model with a double pole has settled, and then gives no settling time.
- `pidtune` and `tune_pid` without a crossover fail with `AlgebraicLoop`, `AtPole` or `Inaccurate` for some plants that could be tuned: those with a
  direct gain of -1, and those with a pole that swings forever where the search looks.
- `pidtune` does not try both signs for a plant with a double zero at DC, and may miss the one that works.
- `c2d` with `.Matched` and `Zpk.system` make a badly scaled model of a double pole whose copies differ by rounding. Its response is right, but
  `zpk` and `transfer_function` then give 0 for it.
- `split`, `system`, `poles` and `transfer_function` may refuse a descriptor model with algebraic equations and a pole at 0 as `Inaccurate`. This happens
  to 2840 of the 5448 such models in the proof.
- A response that is 0 but for rounding may be refused as `Inaccurate`, and `hankel_singular_values` fails with `NotMinimal` for a model whose
  response is constant.
