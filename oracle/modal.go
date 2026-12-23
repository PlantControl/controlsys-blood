package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// modalFixtures records models split by their poles, truncated, scaled and in canonical states.
func modalFixtures() *file {
	f := &file{
		path: "../controlsys/modal_fixtures_tests.blood", namespace: "controlsys", typ: "Modal", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"n: u64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "dt: f64", "cutoff: f64", "omega: Vec<f64>", "stable: u64", "stable_part: Vec<f64>",
			"slow: u64", "slow_part: Vec<f64>", "kept: u64", "truncated: Vec<f64>", "modal_a: Vec<f64>", "companion_a: Vec<f64>", "companion_c: Vec<f64>", "even: Vec<f64>", "prescaled: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(211, 212))
	const m, p = 2, 2
	for c := range 8 {
		n := 3 + c%4
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		dt := 0.0
		if c%2 == 1 {
			dt = 0.5
			for i := range a {
				a[i] *= 0.6
			}
		}
		// States of very different sizes.
		if c >= 4 {
			for i := range n {
				a[i] *= 1000
				a[i*n] /= 1000
			}
			for j := range m {
				b[j] *= 1000
			}
			for i := range p {
				cc[i*n] /= 1000
			}
		}
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		omega := []float64{0.1, 1, 4}
		response := func(s *controlsys.System) string {
			var out []float64
			for _, z := range must(s.FreqResponse(omega)).Data {
				out = append(out, real(z), imag(z))
			}
			return floats(out)
		}
		states := func(s *controlsys.System) string { n, _, _ := s.Dims(); return strconv.Itoa(n) }
		cutoff := 1.0
		st, sl := must(controlsys.Stabsep(s)), must(controlsys.Modsep(s, cutoff))
		tr, err := controlsys.ModalTruncate(s, &controlsys.ModalTruncateOptions{Order: n - 1})
		if err != nil {
			// That splits a pair.
			tr, err = controlsys.ModalTruncate(s, &controlsys.ModalTruncateOptions{Order: n - 2})
		}
		if err != nil {
			panic(err)
		}
		mo, co := must(controlsys.Canon(s, controlsys.CanonModal)), must(controlsys.Canon(s, controlsys.CanonCompanion))
		ev, pr := must(controlsys.Ssbal(s)), must(controlsys.Prescale(s))
		diag := make([]float64, n)
		for i := range n {
			diag[i] = ev.T.At(i, i)
		}
		f.add(strconv.Itoa(n), floats(a), floats(b), floats(cc), floats(d), float(dt), float(cutoff), floats(omega), states(st.Stable), response(st.Stable),
			states(sl.Slow), response(sl.Slow), states(tr.Sys), response(tr.Sys), floats(mo.Sys.A.RawMatrix().Data), floats(co.Sys.A.RawMatrix().Data), floats(co.Sys.C.RawMatrix().Data),
			floats(diag), floats(pr.Info.LeftScale))
	}
	return f
}
