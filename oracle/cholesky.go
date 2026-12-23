package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/blas"
	"plantcontrol.org/v1/gonum/blas/blas64"
	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func choleskyFixtures() *file {
	f := &file{
		path: "../dlapack/cholesky_fixtures_tests.blood", namespace: "dlapack", typ: "Cholesky",
		fields: []string{
			"name: str", "upper: bool", "n: u64", "lda: u64", "a: Vec<f64>", "ok: bool", "factor: Vec<f64>",
			"anorm: f64", "rcond: f64", "inverse: Vec<f64>", "b: Vec<f64>", "x: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(5, 6))
	add := func(name string, n, lda int, a []float64) {
		impl := gonum.Implementation{}
		for _, uplo := range []blas.Uplo{blas.Upper, blas.Lower} {
			factor := slices.Clone(a)
			ok := impl.Dpotrf(uplo, n, factor, lda)
			anorm := impl.Dlange(lapack.MaxColumnSum, n, n, a, lda, make([]float64, n))
			var rcond float64
			var inverse, b, x []float64
			if ok {
				rcond = impl.Dpocon(uplo, n, factor, lda, anorm, make([]float64, 3*n), make([]int, n))
				inverse = slices.Clone(factor)
				impl.Dpotri(uplo, n, inverse, lda)
				b = random(rnd, 2*n)
				x = slices.Clone(b)
				impl.Dpotrs(uplo, n, 2, factor, lda, x, 2)
			} else {
				factor = nil
			}
			f.add(str(name), strconv.FormatBool(uplo == blas.Upper), strconv.Itoa(n), strconv.Itoa(lda), floats(a),
				strconv.FormatBool(ok), floats(factor), float(anorm), float(rcond), floats(inverse), floats(b), floats(x))
		}
	}
	gram := func(n, lda int) []float64 {
		g, a := random(rnd, n*(n+2)), random(rnd, n*lda)
		blas64.Implementation().Dgemm(blas.NoTrans, blas.Trans, n, n, n+2, 1, g, n+2, g, n+2, 0, a, lda)
		return a
	}
	add("one", 1, 1, []float64{9})
	add("square", 5, 5, gram(5, 5))
	add("padded", 7, 9, gram(7, 9))
	add("indefinite", 3, 3, []float64{4, 2, 0, 2, 1, 3, 0, 3, 5})
	return f
}
