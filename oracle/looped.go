package main

import (
	"math"
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// loopedFixtures records stability, peak gain, margins and covariance of models with delays.
func loopedFixtures() *file {
	f := &file{
		path: "../controlsys/looped_fixtures_tests.blood", namespace: "controlsys", typ: "Late", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "input: Vec<f64>", "output: Vec<f64>", "path: Vec<f64>", "gain: f64",
			"stable: bool", "peak: f64", "gain_margin: f64", "gain_at: f64", "phase_margin: f64", "phase_at: f64", "covariance: Vec<f64>",
		},
	}
	// 999 stands for a margin that is not there.
	known := func(x float64, ok bool) string {
		if !ok || math.IsInf(x, 0) {
			return "999.0"
		}
		return float(x)
	}
	rnd := rand.New(rand.NewPCG(181, 182))
	const n, m = 3, 2
	for c := range 10 {
		dt := 0.0
		if c >= 8 {
			dt = 0.5
		}
		a, b, cc := random(rnd, n*n), random(rnd, n*m), random(rnd, m*n)
		for i := range a {
			if dt > 0 {
				a[i] *= 0.3
			} else if i%(n+1) == 0 {
				a[i] -= 3
			}
		}
		delays := func(k int) []float64 {
			d := make([]float64, k)
			for i := range d {
				d[i] = float64(rnd.IntN(5))
				if dt == 0 {
					d[i] *= 0.23
				}
			}
			return d
		}
		in, out, path := delays(m), delays(m), delays(m*m)
		in[0] += 1
		gain := []float64{0.3, 1, 3, 8, 0.7, 2, 5, 1.5, 0.4, 2}[c]
		s := must(controlsys.NewFromSlices(n, m, m, a, b, cc, make([]float64, m*m), dt))
		for _, err := range []error{s.SetInputDelay(in), s.SetOutputDelay(out)} {
			if err != nil {
				panic(err)
			}
		}
		closed := must(controlsys.Feedback(s, must(controlsys.NewGain(mat.NewDense(m, m, []float64{gain, 0, 0, gain}), dt)), -1))
		stable := must(closed.IsStable())
		peak := -1.0
		if stable {
			var err error
			if peak, _, err = controlsys.HinfNorm(closed); err != nil {
				panic(err)
			}
		}
		one := must(controlsys.NewFromSlices(n, 1, 1, a, []float64{gain * b[0], gain * b[2], gain * b[4]}, cc[:n], []float64{0}, dt))
		if err := one.SetInputDelay(in[:1]); err != nil {
			panic(err)
		}
		margin := must(controlsys.Margin(one))
		if err := s.SetDelay(mat.NewDense(m, m, append([]float64(nil), path...))); err != nil {
			panic(err)
		}
		covariance := must(controlsys.Covar(s, mat.NewDense(m, m, []float64{2, 0.5, 0.5, 1})))
		f.add(float(dt), floats(a), floats(b), floats(cc), floats(in), floats(out), floats(path), float(gain),
			strconv.FormatBool(stable), float(peak), known(margin.GainMargin, true), known(margin.PhaseCrossover()), known(margin.PhaseMargin, true), known(margin.GainCrossover()), dense(covariance))
	}
	return f
}
