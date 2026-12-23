package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/blas"
	"plantcontrol.org/v1/gonum/lapack"
	"plantcontrol.org/v1/gonum/lapack/gonum"
)

func symmetricFixtures() *file {
	f := &file{
		path: "../dlapack/symmetric_fixtures_tests.blood", namespace: "dlapack", typ: "Symmetric",
		fields: []string{"name: str", "n: u64", "a: Vec<f64>", "w: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(31, 32))
	add := func(name string, n int, at func(i, j int) float64) {
		a := make([]float64, n*n)
		for i := range n {
			for j := range i + 1 {
				a[i*n+j] = at(i, j)
				a[j*n+i] = a[i*n+j]
			}
		}
		w := make([]float64, n)
		if !(gonum.Implementation{}).Dsyev(lapack.EVNone, blas.Lower, n, slices.Clone(a), n, w, make([]float64, 40*n), 40*n) {
			panic("no convergence for " + name)
		}
		f.add(str(name), strconv.Itoa(n), floats(a), floats(w))
	}
	normal := func(i, j int) float64 { return rnd.NormFloat64() }
	add("one", 1, normal)
	add("two", 2, normal)
	add("random", 7, normal)
	add("diagonal", 4, func(i, j int) float64 {
		if i == j {
			return float64((i * 3) % 4)
		}
		return 0
	})
	add("repeated", 6, func(i, j int) float64 {
		if i == j {
			return 3
		}
		return 1
	})
	add("tight cluster", 6, func(i, j int) float64 {
		if i == j {
			return 1 + 1e-13*float64(i)
		}
		return 1e-14 * rnd.NormFloat64()
	})
	add("glued Wilkinson", 14, func(i, j int) float64 {
		switch i - j {
		case 0:
			return math.Abs(float64(i%7) - 3)
		case 1:
			if i == 7 {
				return 1e-8
			}
			return 1
		}
		return 0
	})
	add("zero", 3, func(i, j int) float64 { return 0 })
	return f
}
