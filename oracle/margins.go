package main

import (
	"math/rand/v2"

	"plantcontrol.org/v2/controlsys/v2"
)

// marginsFixtures records margins and bandwidths of loops with several crossovers.
func marginsFixtures() *file {
	f := &file{
		path: "../controlsys/margins_fixtures_tests.blood", namespace: "controlsys", typ: "Loop", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "gain: Vec<f64>", "gain_at: Vec<f64>",
			"phase: Vec<f64>", "phase_at: Vec<f64>", "bandwidth: f64", "stable: Vec<f64>", "disk: Vec<f64>", "skewed: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(141, 142))
	const n = 6
	for c := range 8 {
		dt := []float64{0, 0.2}[c%2]
		a, b, cc, d := random(rnd, n*n), random(rnd, n), random(rnd, n), []float64{0}
		// Three lightly damped modes, a little coupled.
		for i := range a {
			a[i] *= 0.02
		}
		for k := range 3 {
			w := []float64{1, 2.5, 7}[k]
			if dt > 0 {
				w *= 0.3
			}
			i := 2 * k
			a[i*n+i] -= 0.1
			a[(i+1)*n+i+1] -= 0.1
			a[i*n+i+1] += w
			a[(i+1)*n+i] -= w
		}
		if c >= 4 {
			// Weak enough for most to be stable.
			for i := range cc {
				cc[i] *= 0.15
			}
		}
		s := must(controlsys.NewFromSlices(n, 1, 1, a, b, cc, d, 0))
		if dt > 0 {
			s = must(s.C2D(dt*2, controlsys.C2DOptions{Method: controlsys.C2DMethodZOH}))
			dt *= 2
		}
		raw := func(k int) []float64 {
			switch k {
			case 0:
				return append([]float64(nil), s.A.RawMatrix().Data...)
			case 1:
				return append([]float64(nil), s.B.RawMatrix().Data...)
			}
			return append([]float64(nil), s.C.RawMatrix().Data...)
		}
		m := must(controlsys.AllMargin(s))
		disk := func(skew float64) (bool, string) {
			r := must(controlsys.DiskMarginSkew(s, skew))
			w, ok := r.Frequency()
			if !ok {
				return false, floats([]float64{})
			}
			return true, floats([]float64{r.Alpha, r.GainMargin[0], r.GainMargin[1], r.PhaseMargin, w, r.PeakSensitivity})
		}
		stable, even := disk(0)
		_, skewed := disk(0.7)
		is := 0.0
		if stable {
			is = 1
		}
		f.add(float(dt), floats(raw(0)), floats(raw(1)), floats(raw(2)), floats(d), floats(m.GainMargins), floats(m.PhaseCrossFreqs),
			floats(m.PhaseMargins), floats(m.GainCrossFreqs), float(must(controlsys.Bandwidth(s, -3))), floats([]float64{is}), even, skewed)
	}
	return f
}
