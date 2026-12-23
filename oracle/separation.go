package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func separationFixtures() *file {
	f := &file{
		path: "../dlapack/separation_fixtures_tests.blood", namespace: "dlapack", typ: "Separated",
		fields: []string{"n: u64", "m: u64", "t: Vec<f64>", "s: f64", "sep: f64", "b: Vec<f64>", "pa: Vec<f64>", "pl: f64", "pr: f64"},
	}
	impl := gonum.Implementation{}
	rnd := rand.New(rand.NewPCG(71, 72))
	const n = 7
	for range 3 {
		t, a, b := random(rnd, n*n), random(rnd, n*n), random(rnd, n*n)
		wr, wi, be := make([]float64, n), make([]float64, n), make([]float64, n)
		work, iwork := make([]float64, 100*n), make([]int, 10*n)
		none := func(_, _ float64) bool { return false }
		if _, ok := impl.Dgees(lapack.SchurNone, lapack.SortNone, none, n, t, n, wr, wi, nil, 1, work, len(work), nil); !ok {
			panic("dgees")
		}
		if _, ok := impl.Dgges(lapack.SchurNone, lapack.SchurNone, lapack.SortNone, nil, n, a, n, b, n, wr, wi, be, nil, 1, nil, 1, work, len(work), nil); !ok {
			panic("dgges")
		}
		for m := 1; m < n; m++ {
			if t[m*n+m-1] != 0 || a[m*n+m-1] != 0 {
				continue
			}
			sel := make([]bool, n)
			for i := range m {
				sel[i] = true
			}
			_, s, sep, ok := impl.Dtrsen(3, false, sel, n, t, n, nil, 1, wr, wi, work, len(work), iwork, len(iwork))
			_, pl, pr, _, ok2 := impl.Dtgsen(1, false, false, sel, n, a, n, b, n, wr, wi, be, nil, 1, nil, 1, work, len(work), iwork, len(iwork))
			if !ok || !ok2 {
				panic("reordering")
			}
			f.add(strconv.Itoa(n), strconv.Itoa(m), floats(t), float(s), float(sep), floats(b), floats(a), float(pl), float(pr))
		}
	}
	return f
}
