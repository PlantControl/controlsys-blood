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

func svdFixtures() *file {
	f := &file{
		path: "../dlapack/svd_fixtures_tests.blood", namespace: "dlapack", typ: "Singular",
		fields: []string{"name: str", "m: u64", "n: u64", "a: Vec<f64>", "s: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(41, 42))
	add := func(name string, m, n int, at func(i, j int) float64) {
		a := make([]float64, m*n)
		for i := range m {
			for j := range n {
				a[i*n+j] = at(i, j)
			}
		}
		s := make([]float64, min(m, n))
		work := make([]float64, 100*(m+n))
		if !(gonum.Implementation{}).Dgesvd(lapack.SVDNone, lapack.SVDNone, m, n, slices.Clone(a), n, s, nil, 1, nil, 1, work, len(work)) {
			panic("no convergence for " + name)
		}
		f.add(str(name), strconv.Itoa(m), strconv.Itoa(n), floats(a), floats(s))
	}
	normal := func(i, j int) float64 { return rnd.NormFloat64() }
	add("one", 1, 1, normal)
	add("row", 1, 4, normal)
	add("column", 4, 1, normal)
	add("square", 5, 5, normal)
	add("tall", 9, 4, normal)
	add("wide", 3, 8, normal)
	add("rank two", 6, 5, func(i, j int) float64 { return float64(i+1) + float64((i*i)%5)*float64(j) })
	add("repeated", 4, 4, func(i, j int) float64 {
		if i == j {
			return 2
		}
		return 0
	})
	add("zero", 4, 3, func(i, j int) float64 { return 0 })
	return f
}

// rankFixtures holds the rank that gonum's pivoted QR and Dlaic1 give, found as Dgelsy finds it.
func rankFixtures() *file {
	f := &file{
		path: "../dlapack/rank_fixtures_tests.blood", namespace: "dlapack", typ: "Rank",
		fields: []string{"name: str", "m: u64", "n: u64", "a: Vec<f64>", "jpvt: Vec<u64>", "diagonal: Vec<f64>", "rank: u64", "largest: f64", "smallest: f64"},
	}
	impl := gonum.Implementation{}
	rnd := rand.New(rand.NewPCG(51, 52))
	add := func(name string, m, n, r int, grade float64) {
		left, right := make([]float64, m*r), make([]float64, r*n)
		for i := range left {
			left[i] = rnd.NormFloat64() * math.Pow(grade, float64(i%r))
		}
		for i := range right {
			right[i] = rnd.NormFloat64()
		}
		a := make([]float64, m*n)
		impl.Dlaset(blas.All, m, n, 0, 0, a, n)
		for i := range m {
			for j := range n {
				for k := range r {
					a[i*n+j] += left[i*r+k] * right[k*n+j]
				}
			}
		}
		k := min(m, n)
		qr := slices.Clone(a)
		jpvt := make([]int, n)
		for i := range jpvt {
			jpvt[i] = -1
		}
		work := make([]float64, 100*n)
		impl.Dgeqp3(m, n, qr, n, jpvt, make([]float64, k), work, len(work))
		diagonal := make([]float64, k)
		for i := range k {
			diagonal[i] = qr[i*n+i]
		}
		low, high := []float64{1}, []float64{1}
		smin, smax := math.Abs(qr[0]), math.Abs(qr[0])
		rank := 1
		for ; rank < k; rank++ {
			w := make([]float64, rank)
			for i := range w {
				w[i] = qr[i*n+rank]
			}
			gamma := qr[rank*n+rank]
			lo, s1, c1 := impl.Dlaic1(2, rank, low, smin, w, gamma)
			hi, s2, c2 := impl.Dlaic1(1, rank, high, smax, w, gamma)
			if hi*1e-12 > lo {
				break
			}
			for i := range rank {
				low[i] *= s1
				high[i] *= s2
			}
			low, high = append(low, c1), append(high, c2)
			smin, smax = lo, hi
		}
		f.add(str(name), strconv.Itoa(m), strconv.Itoa(n), floats(a), ints(jpvt), floats(diagonal), strconv.Itoa(rank),
			floats([]float64{smax})[1:len(floats([]float64{smax}))-1], floats([]float64{smin})[1:len(floats([]float64{smin}))-1])
	}
	add("full rank", 6, 6, 6, 1)
	add("graded, rank four", 8, 7, 4, 1e-2)
	add("steeply graded", 7, 9, 5, 1e-4)
	add("rank one", 5, 4, 1, 1)
	return f
}
