package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// zerosFixtures records transmission zeros, normal ranks and the damping of poles.
func zerosFixtures() *file {
	f := &file{
		path: "../controlsys/zeros_fixtures_tests.blood", namespace: "controlsys", typ: "ZeroSet", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"m: u64", "p: u64", "dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>",
			"zeros: Vec<f64>", "rank: u64", "poles: Vec<f64>", "damping: Vec<f64>", "grid: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(121, 122))
	const n = 5
	for _, s := range []struct {
		m, p int
		dt   float64
		// How much of D is there: none, one row, or all.
		rows int
	}{{1, 1, 0, 0}, {1, 1, 0.1, 1}, {2, 2, 0, 0}, {2, 2, 0.5, 1}, {2, 2, 0, 2}, {3, 3, 0, 1}, {2, 3, 0, 1}, {3, 2, 0, 0}} {
		a, b, c, d := random(rnd, n*n), random(rnd, n*s.m), random(rnd, s.p*n), random(rnd, s.p*s.m)
		for i := s.rows * s.m; i < len(d); i++ {
			d[i] = 0
		}
		sys := must(controlsys.NewFromSlices(n, s.m, s.p, a, b, c, d, s.dt))
		z := must(sys.ZerosDetail())
		pairs := func(v []complex128) string {
			var out []float64
			for _, x := range v {
				out = append(out, real(x), imag(x))
			}
			return floats(out)
		}
		var poles []complex128
		var damping []float64
		for _, p := range must(controlsys.Damp(sys)) {
			poles = append(poles, p.Pole)
			damping = append(damping, p.Wn, p.Zeta, p.Tau)
		}
		f.add(strconv.Itoa(s.m), strconv.Itoa(s.p), float(s.dt), floats(a), floats(b), floats(c), floats(d),
			pairs(z.Zeros), strconv.Itoa(z.Rank), pairs(poles), floats(damping), floats(must(sys.DefaultFrequencyGrid(7))))
	}
	return f
}
