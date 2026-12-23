package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func conditionFixtures() *file {
	f := &file{
		path: "../dlapack/condition_fixtures_tests.blood", namespace: "dlapack", typ: "Condition",
		fields: []string{
			"name: str", "n: u64", "lda: u64", "a: Vec<f64>", "max: f64", "one: f64", "inf: f64", "frobenius: f64",
			"rcond_one: f64", "rcond_inf: f64", "invertible: bool", "inverse: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(3, 4))
	add := func(name string, n, lda int, a []float64) {
		impl := gonum.Implementation{}
		norm := func(kind lapack.MatrixNorm) float64 { return impl.Dlange(kind, n, n, a, lda, make([]float64, n)) }
		one, inf := norm(lapack.MaxColumnSum), norm(lapack.MaxRowSum)
		lu, ipiv := slices.Clone(a), make([]int, n)
		impl.Dgetrf(n, n, lu, lda, ipiv)
		rcond := func(kind lapack.MatrixNorm, anorm float64) string {
			return float(impl.Dgecon(kind, n, lu, lda, anorm, make([]float64, 4*n), make([]int, n)))
		}
		rcondOne, rcondInf := rcond(lapack.MaxColumnSum, one), rcond(lapack.MaxRowSum, inf)
		ok := impl.Dgetri(n, lu, lda, ipiv, make([]float64, 64*n), 64*n)
		var inverse []float64
		if ok {
			inverse = lu
		}
		f.add(str(name), strconv.Itoa(n), strconv.Itoa(lda), floats(a), float(norm(lapack.MaxAbs)), float(one), float(inf),
			float(norm(lapack.Frobenius)), rcondOne, rcondInf, strconv.FormatBool(ok), floats(inverse))
	}
	add("one", 1, 1, []float64{-4})
	add("square", 5, 5, random(rnd, 25))
	add("padded", 8, 11, random(rnd, 88))
	hilbert := make([]float64, 36)
	for i := range hilbert {
		hilbert[i] = 1 / float64(i/6+i%6+1)
	}
	add("nearly singular", 6, 6, hilbert)
	add("singular", 3, 3, []float64{1, 2, 3, 2, 4, 6, 1, -1, 5})
	add("huge", 2, 2, []float64{1e300, 2e300, -3e300, 1e300})
	add("tiny", 2, 2, []float64{1e-300, 2e-300, -3e-300, 1e-300})
	add("badly scaled", 3, 3, []float64{1e150, 2, 3, 4, 1e-150, 6, 7, 8, 1})
	return f
}
