package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// implicitFixtures records Riccati results with an E: 0 is Care or Dare, 1 Lqi and 2 Kalman, each in both time domains.
func implicitFixtures() *file {
	f := &file{
		path: "../controlsys/implicit_fixtures_tests.blood", namespace: "controlsys", typ: "Implicit", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"kind: u64", "n: u64", "m: u64", "p: u64", "dt: f64", "e: Vec<f64>", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>",
			"q: Vec<f64>", "r: Vec<f64>", "s: Vec<f64>", "x: Vec<f64>", "gain: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(281, 282))
	for c := range 12 {
		kind, n, m, p := c%3, []int{2, 5}[c/6], []int{1, 2}[c/6], []int{1, 2}[c/6]
		dt := 0.2 * float64(c/3%2)
		e, a, b, o, d := random(rnd, n*n), random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		for i := range n {
			e[i*n+i] += 2
		}
		em := mat.NewDense(n, n, e)
		sys := must(controlsys.NewDescriptor(mat.NewDense(n, n, a), mat.NewDense(n, m, b), mat.NewDense(p, n, o), mat.NewDense(p, m, d), em, dt))
		size, small := []int{n, n + p, m}[kind], []int{m, m, p}[kind]
		q, r := weight(rnd, size), weight(rnd, small)
		s := mat.NewDense(size, small, random(rnd, size*small))
		s.Scale(0.1, s)
		var res *controlsys.RiccatiResult
		switch {
		case kind == 0 && dt == 0:
			res = must(controlsys.Care(sys.A, sys.B, q, r, &controlsys.RiccatiOpts{S: s, E: em}))
		case kind == 0:
			res = must(controlsys.Dare(sys.A, sys.B, q, r, &controlsys.RiccatiOpts{S: s, E: em}))
		case kind == 1:
			res = must(controlsys.Lqi(sys, q, r, &controlsys.RiccatiOpts{S: s}))
		case kind == 2:
			res = must(controlsys.Kalman(sys, q, r, s, nil))
		}
		f.add(strconv.Itoa(kind), strconv.Itoa(n), strconv.Itoa(m), strconv.Itoa(p), float(dt), floats(e), floats(a), floats(b), floats(o), floats(d),
			dense(q), dense(r), dense(s), dense(res.X), dense(res.K))
	}
	return f
}
