package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func spectrumFixtures() *file {
	f := &file{
		path: "../dlapack/spectrum_fixtures_tests.blood", namespace: "dlapack", typ: "Spectrum",
		fields: []string{
			"name: str", "n: u64", "a: Vec<f64>", "balanced: Vec<f64>", "lo: u64", "hi: u64", "scale: Vec<f64>",
			"reduced: Vec<f64>", "tau: Vec<f64>", "wr: Vec<f64>", "wi: Vec<f64>", "tolerance: f64",
		},
	}
	rnd := rand.New(rand.NewPCG(9, 10))
	impl := gonum.Implementation{}
	add := func(name string, n int, tolerance float64, a []float64) {
		balanced, scale, tau := slices.Clone(a), make([]float64, n), make([]float64, n-1)
		ilo, ihi := impl.Dgebal(lapack.PermuteScale, n, balanced, n, scale)
		reduced := slices.Clone(balanced)
		impl.Dgehrd(n, ilo, ihi, reduced, n, tau, make([]float64, 64*n+5000), 64*n+5000)
		h, wr, wi := slices.Clone(reduced), make([]float64, n), make([]float64, n)
		if left := impl.Dhseqr(lapack.EigenvaluesOnly, lapack.SchurNone, n, ilo, ihi, h, n, wr, wi, nil, 1, make([]float64, 11*n), 11*n); left != 0 {
			panic("no convergence for " + name)
		}
		f.add(str(name), strconv.Itoa(n), floats(a), floats(balanced), strconv.Itoa(ilo), strconv.Itoa(ihi+1), floats(scale),
			floats(reduced), floats(tau), floats(wr), floats(wi), float(tolerance))
	}
	graded := func(n int) []float64 {
		a := random(rnd, n*n)
		for i := range a {
			a[i] = math.Ldexp(a[i], 6*(i/n-i%n))
		}
		return a
	}
	add("one", 1, 1e-14, []float64{-3})
	add("real pair", 2, 1e-14, []float64{1, 2, 3, 4})
	add("complex pair", 2, 1e-14, []float64{1, 2, -3, 4})
	add("random", 6, 1e-13, random(rnd, 36))
	add("larger random", 9, 1e-13, random(rnd, 81))
	add("graded", 5, 1e-11, graded(5))
	add("isolated", 5, 1e-13, []float64{
		1, 0, 2, 0, 3,
		0, 5, 0, 0, 0,
		4, 1, 1, 0, 2,
		1, 2, 3, 7, 4,
		-2, 1, 0, 0, 1,
	})
	add("triangular", 4, 1e-14, []float64{1, 0, 0, 0, 2, 3, 0, 0, 4, 5, 6, 0, 7, 8, 9, 10})
	add("cyclic", 4, 1e-13, []float64{0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0})
	add("repeated", 3, 1e-13, []float64{2, 1, 1, 1, 2, 1, 1, 1, 2})
	// The companion matrix of (x-1)^3: one eigenvector, so errors grow as the cube root of epsilon.
	add("defective", 3, 1e-4, []float64{3, -3, 1, 1, 0, 0, 0, 1, 0})
	add("zero", 3, 1e-14, make([]float64, 9))
	return f
}
