# Porting rules

**Source.** Port from `plantcontrol.org/v1/gonum` v0.20.28, the version controlsys requires, in
`lapack/gonum` and `blas/gonum`. Record a deliberate difference in the routine's doc comment.

**Layout.** Row-major: element `(i, j)` is `a[i * lda + j]`. Padding past the last column is never
read or written. Test with non-symmetric matrices and `lda > n`.

**Aliasing.** Go passes overlapping slices of one matrix to BLAS. Blood rejects a read-only view
that is live beside a writable view of the same buffer, and cannot split one buffer in two at a
runtime index. So:

1. A routine takes each matrix as its own slice.
2. A caller working in place copies the read-only panel or triangle into workspace first. For a
   blocked factorization this is O(n^2) work beside O(n^3).
3. Row and column operations inside one matrix use the `_in` routines (`dblas.dswap_in`,
   `dblas.daxpy_in`), which take one buffer and two offsets.

**Errors.** Wrong dimensions, strides or lengths are caller bugs: state them with `requires`, which
traps. Numerical outcomes (singular, not positive definite, not converged) are returned.

**Ranges and indices.** `u64`, half-open ranges, zero-based pivots.

**Go bugs.** Do not port them. When a result differs from Go, settle which is right with exact or
high-precision arithmetic, make the port right, and check whether Go's main branch already has a fix.

**Checking.** Use three kinds of evidence, as they apply:

- Exact: on small whole numbers `f64` sums are exact, so compare BLAS results bit for bit.
- Residual: bound `||PA - LU||` and the like by a small multiple of `n * eps * ||A||`.
- Fixture: compare with gonum's output from `oracle/`. Signs, order and basis of eigenvectors, Schur
  forms and singular vectors may differ and still be right, so use residuals for those.

Put NaN in every triangle or diagonal a routine promises not to read.

**Fixtures.** `cd oracle && go run .` rewrites the `*_fixtures_tests.blood` files. Never edit them.

## Blood style

Follow Blood's own `docs/blood-style.md`. The points that come up most here:

- Mark every item `pub` or `priv`. A bare item is public. Helpers shared by files are free `priv fn`s, because a
  private method is only visible in its own file.
- Name a mode with an enum such as `Vectors`, never a `bool` parameter.
- Unwrap with `?` or `let .Some(x) = ... else { fail ... }`, and fail with the short form `.Singular`.
- A constructor that keeps its argument takes it by `move`.
- Write one `assert` per fact.
- LAPACK routine names stay as they are; other names follow the Blood Lexicon, which `blood lint` checks.

## Conventions that differ from gonum

- Index ranges are half-open: the active block of a Hessenberg matrix is `lo..hi`, where `hi` is gonum's `ihi + 1`.
- Householder vectors are passed written out in full, with their leading 1 and zeros, because reading them from the
  matrix being updated would need two views of one buffer.
- Routines allocate their own workspace. There are no `work`, `lwork` or workspace queries.
- Where a port deliberately departs from gonum, its doc comment says so.
