package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// weight is a random symmetric positive definite matrix.
func weight(rnd *rand.Rand, n int) *mat.Dense {
	half := mat.NewDense(n, n, random(rnd, n*n))
	w := mat.NewDense(n, n, nil)
	w.Mul(half, half.T())
	for i := range n {
		w.Set(i, i, w.At(i, i)+1)
		for j := range i {
			w.Set(i, j, w.At(j, i))
		}
	}
	return w
}

// riccatiFixtures records regulators with cross weights: 0 is Lqr, 1 Dlqr, 2 Lqi and 3 Lqrd.
func riccatiFixtures() *file {
	f := &file{
		path: "../controlsys/riccati_fixtures_tests.blood", namespace: "controlsys", typ: "Regulated", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"kind: u64", "n: u64", "m: u64", "p: u64", "dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>",
			"q: Vec<f64>", "r: Vec<f64>", "s: Vec<f64>", "x: Vec<f64>", "gain: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(181, 182))
	for c := range 12 {
		kind, n, m, p := c%4, []int{2, 4, 7}[c/4], []int{1, 2, 3}[c/4], []int{1, 1, 2}[c/4]
		dt := 0.0
		if kind == 1 || kind == 3 || (kind == 2 && c > 4) {
			dt = 0.2
		}
		a, b, o, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		if kind == 1 {
			// A state that forgets itself makes A singular.
			for i := range n {
				a[i*n] = 0
			}
		}
		size := n
		if kind == 2 {
			size += p
		}
		q, r := weight(rnd, size), weight(rnd, m)
		s := mat.NewDense(size, m, random(rnd, size*m))
		s.Scale(0.1, s)
		opts := &controlsys.RiccatiOpts{S: s}
		am, bm := mat.NewDense(n, n, a), mat.NewDense(n, m, b)
		var res *controlsys.RiccatiResult
		switch kind {
		case 0:
			res = must(controlsys.Lqr(am, bm, q, r, opts))
		case 1:
			res = must(controlsys.Dlqr(am, bm, q, r, opts))
		case 2:
			res = must(controlsys.Lqi(must(controlsys.NewFromSlices(n, m, p, a, b, o, d, dt)), q, r, opts))
		case 3:
			res = must(controlsys.Lqrd(am, bm, q, r, dt, opts))
		}
		f.add(strconv.Itoa(kind), strconv.Itoa(n), strconv.Itoa(m), strconv.Itoa(p), float(dt), floats(a), floats(b), floats(o), floats(d),
			dense(q), dense(r), dense(s), dense(res.X), dense(res.K))
	}
	return f
}
