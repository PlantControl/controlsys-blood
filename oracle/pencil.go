package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func pencilFixtures() *file {
	f := &file{
		path: "../dlapack/pair_fixtures_tests.blood", namespace: "dlapack", typ: "Pair",
		fields: []string{"name: str", "n: u64", "a: Vec<f64>", "b: Vec<f64>", "alphar: Vec<f64>", "alphai: Vec<f64>", "beta: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(61, 62))
	add := func(name string, n int, a, b []float64) {
		ar, ai, be := make([]float64, n), make([]float64, n), make([]float64, n)
		work := make([]float64, 100*n)
		if !(gonum.Implementation{}).Dggev(lapack.LeftEVNone, lapack.RightEVNone, n, slices.Clone(a), n, slices.Clone(b), n, ar, ai, be, nil, 1, nil, 1, work, len(work)) {
			panic("no convergence for " + name)
		}
		f.add(str(name), strconv.Itoa(n), floats(a), floats(b), floats(ar), floats(ai), floats(be))
	}
	add("one", 1, []float64{3}, []float64{-2})
	add("rotation", 2, []float64{1, 2, -2, 1}, []float64{2, 0.5, 0, 1})
	add("random", 6, random(rnd, 36), random(rnd, 36))
	add("one infinite", 3, random(rnd, 9), []float64{1, 2, 3, 2, 4, 6, 0, 1, 1})
	add("two infinite", 4, random(rnd, 16), []float64{1, 0, 2, 0, 0, 0, 0, 0, 3, 0, 1, 0, 0, 0, 0, 0})
	add("permuted triangle", 3, []float64{0, 0, 2, 5, 1, 7, 0, 4, 9}, []float64{0, 0, 1, 1, 6, 2, 0, 2, 3})
	add("zero B", 2, random(rnd, 4), []float64{0, 0, 0, 0})
	// The pencil whose finite eigenvalues are the transmission zeros of a small system.
	add("system zeros", 4, []float64{0, 1, 0, 0, 0, 0, 1, 0, -6, -11, -6, 1, 2, 3, 1, 0}, []float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0})
	return f
}
