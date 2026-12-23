package main

import (
	"math/rand/v2"

	"plantcontrol.org/v2/controlsys/v2"
)

// reduceFixtures records Hankel singular values, reduced responses and staircase steps.
func reduceFixtures() *file {
	f := &file{
		path: "../controlsys/reduce_fixtures_tests.blood", namespace: "controlsys", typ: "Reduction", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "steps: Vec<f64>", "back_steps: Vec<f64>",
			"hankel: Vec<f64>", "omega: Vec<f64>", "matched: Vec<f64>", "truncated: Vec<f64>", "modred: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(111, 112))
	const n, m, p = 5, 2, 2
	for c := range 4 {
		dt := []float64{0, 0.2, 0, 0.2}[c]
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		for i := range a {
			if dt > 0 {
				a[i] *= 0.2
			} else if i%(n+1) == 0 {
				a[i] -= 4
			}
		}
		if c >= 2 {
			// The second input repeats the first, so the staircase has more steps.
			for i := range n {
				b[i*m+1] = 2 * b[i*m]
			}
		}
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		omega := []float64{0, 0.3, 2, 10}
		response := func(s *controlsys.System) string {
			var out []float64
			for _, z := range must(s.FreqResponse(omega)).Data {
				out = append(out, real(z), imag(z))
			}
			return floats(out)
		}
		whole := func(k []int) string {
			v := make([]float64, len(k))
			for i := range k {
				v[i] = float64(k[i])
			}
			return floats(v)
		}
		cf, of := must(controlsys.CtrbF(s.A, s.B, s.C, 0)), must(controlsys.ObsvF(s.A, s.B, s.C, 0))
		matched, hsv, err := controlsys.Balred(s, 3, controlsys.BalredOptions{StateProjection: controlsys.MatchDC})
		if err != nil {
			panic(err)
		}
		truncated, _, err := controlsys.Balred(s, 3, controlsys.BalredOptions{StateProjection: controlsys.Truncate})
		if err != nil {
			panic(err)
		}
		f.add(float(dt), floats(a), floats(b), floats(cc), floats(d), whole(cf.K), whole(of.K),
			floats(hsv), floats(omega), response(matched), response(truncated), response(must(controlsys.Modred(s, []int{1, 3}, controlsys.MatchDC))))
	}
	return f
}
