package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/blas"
	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func qrFixtures() *file {
	f := &file{
		path: "../dlapack/qr_fixtures_tests.blood", namespace: "dlapack", typ: "Qr",
		fields: []string{
			"name: str", "m: u64", "n: u64", "lda: u64", "a: Vec<f64>", "qr: Vec<f64>", "tau: Vec<f64>",
			"norms: Vec<f64>", "rcond: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(7, 8))
	impl := gonum.Implementation{}
	add := func(name string, m, n, lda int, a []float64) {
		qr, tau := slices.Clone(a), make([]float64, min(m, n))
		impl.Dgeqrf(m, n, qr, lda, tau, make([]float64, 64*n), 64*n)
		// Norms of the factored matrix's triangles, in the order the test walks the options.
		var norms, rcond []float64
		for _, uplo := range []blas.Uplo{blas.Upper, blas.Lower} {
			for _, diag := range []blas.Diag{blas.NonUnit, blas.Unit} {
				for _, norm := range []lapack.MatrixNorm{lapack.MaxAbs, lapack.MaxColumnSum, lapack.MaxRowSum, lapack.Frobenius} {
					norms = append(norms, impl.Dlantr(norm, uplo, diag, m, n, a, lda, make([]float64, max(m, n))))
				}
				if m == n {
					for _, norm := range []lapack.MatrixNorm{lapack.MaxColumnSum, lapack.MaxRowSum} {
						rcond = append(rcond, impl.Dtrcon(norm, uplo, diag, n, a, lda, make([]float64, 3*n), make([]int, n)))
					}
				}
			}
		}
		f.add(str(name), strconv.Itoa(m), strconv.Itoa(n), strconv.Itoa(lda), floats(a), floats(qr), floats(tau),
			floats(norms), floats(rcond))
	}
	add("one", 1, 1, 1, []float64{-3})
	add("square", 5, 5, 5, random(rnd, 25))
	add("tall", 8, 4, 6, random(rnd, 48))
	add("wide", 3, 7, 7, random(rnd, 21))
	add("zero column", 4, 3, 3, []float64{1, 0, 2, 3, 0, 4, 5, 0, 6, 7, 0, 9})
	add("zero rows", 4, 3, 3, []float64{1, 2, 3, 4, 5, 6, 0, 0, 0, 0, 0, 0})
	add("tiny", 3, 2, 2, []float64{1e-310, 2e-310, 3e-310, 4e-310, 5e-310, 7e-310})
	add("huge", 3, 2, 2, []float64{1e300, 2e300, 3e300, 4e300, 5e300, 7e300})
	return f
}
