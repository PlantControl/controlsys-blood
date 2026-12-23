package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/blas"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func luFixtures() *file {
	f := &file{
		path: "../dlapack/lu_fixtures_tests.blood", namespace: "dlapack", typ: "Lu",
		fields: []string{
			"name: str", "m: u64", "n: u64", "lda: u64", "a: Vec<f64>", "ok: bool", "lu: Vec<f64>",
			"ipiv: Vec<u64>", "nrhs: u64", "b: Vec<f64>", "x: Vec<f64>", "xt: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(1, 2))
	singular := []float64{1, 2, 3, 2, 4, 6, 1, -1, 5}
	add := func(name string, m, n, lda int, a []float64) {
		impl := gonum.Implementation{}
		lu, ipiv := slices.Clone(a), make([]int, min(m, n))
		ok := impl.Dgetrf(m, n, lu, lda, ipiv)
		const nrhs = 2
		var b, x, xt []float64
		if m == n && ok {
			b = random(rnd, n*nrhs)
			x, xt = slices.Clone(b), slices.Clone(b)
			impl.Dgetrs(blas.NoTrans, n, nrhs, lu, lda, ipiv, x, nrhs)
			impl.Dgetrs(blas.Trans, n, nrhs, lu, lda, ipiv, xt, nrhs)
		}
		f.add(str(name), strconv.Itoa(m), strconv.Itoa(n), strconv.Itoa(lda), floats(a), strconv.FormatBool(ok),
			floats(lu), ints(ipiv), strconv.Itoa(nrhs), floats(b), floats(x), floats(xt))
	}
	add("one", 1, 1, 1, []float64{-3})
	add("square", 5, 5, 5, random(rnd, 25))
	add("padded", 6, 6, 9, random(rnd, 54))
	add("wide", 3, 6, 6, random(rnd, 18))
	add("tall", 7, 4, 5, random(rnd, 35))
	add("singular", 3, 3, 3, singular)
	add("zero column", 3, 3, 3, []float64{0, 1, 2, 0, 3, 4, 0, 5, 7})
	return f
}
