package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/blas"
	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func schurForm(n int, a []float64) []float64 {
	t := slices.Clone(a)
	_, ok := gonum.Implementation{}.Dgees(lapack.SchurNone, lapack.SortNone, nil, n, t, n, make([]float64, n), make([]float64, n),
		nil, 1, make([]float64, 64*n), 64*n, nil)
	if !ok {
		panic("no convergence")
	}
	return t
}

func sylvesterFixtures() *file {
	f := &file{
		path: "../dlapack/sylvester_fixtures_tests.blood", namespace: "dlapack", typ: "Sylvester",
		fields: []string{
			"name: str", "m: u64", "n: u64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "x: Vec<f64>", "exact: Vec<bool>",
		},
	}
	rnd := rand.New(rand.NewPCG(11, 12))
	add := func(name string, m, n int, a, b []float64) {
		c := random(rnd, m*n)
		var xs []float64
		exact := "["
		for _, ta := range []blas.Transpose{blas.NoTrans, blas.Trans} {
			for _, tb := range []blas.Transpose{blas.NoTrans, blas.Trans} {
				for _, sign := range []int{1, -1} {
					x := slices.Clone(c)
					scale, ok := gonum.Implementation{}.Dtrsyl(ta, tb, sign, m, n, a, m, b, n, x, n)
					if scale != 1 {
						panic("unexpected scaling")
					}
					xs = append(xs, x...)
					if len(exact) > 1 {
						exact += ", "
					}
					exact += strconv.FormatBool(ok)
				}
			}
		}
		f.add(str(name), strconv.Itoa(m), strconv.Itoa(n), floats(a), floats(b), floats(c), floats(xs), exact+"]")
	}
	for _, size := range [][2]int{{1, 1}, {2, 3}, {5, 4}, {6, 7}} {
		m, n := size[0], size[1]
		add("random", m, n, schurForm(m, random(rnd, m*m)), schurForm(n, random(rnd, n*n)))
	}
	add("shared eigenvalue", 2, 2, []float64{1, 5, 0, 2}, []float64{3, 1, 0, -2})
	return f
}
