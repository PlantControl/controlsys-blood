package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// simulateFixtures records time responses of models with delays outside them.
func simulateFixtures() *file {
	f := &file{
		path: "../controlsys/simulate_fixtures_tests.blood", namespace: "controlsys", typ: "Simulated", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "input: Vec<f64>", "output: Vec<f64>", "tau: Vec<f64>",
			"x0: Vec<f64>", "u: Vec<f64>", "every: f64", "forced: Vec<f64>",
			"samples: u64", "end: f64", "step: Vec<f64>",
			"impulse_samples: u64", "impulse_end: f64", "impulse: Vec<f64>",
			"initial_samples: u64", "initial_end: f64", "initial: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(101, 102))
	const n, m, p, steps = 2, 2, 2, 12
	for c := range 6 {
		dt := []float64{0, 0, 0, 0.5, 0.5, 0}[c]
		a := random(rnd, n*n)
		for i := range a {
			if dt > 0 {
				a[i] *= 0.3
			} else if i%(n+1) == 0 {
				a[i] += []float64{-2, -2, 1, 0, 0, -3}[c]
			}
		}
		b, cc, d := random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		delays := func(k int, whole float64) []float64 {
			v := make([]float64, k)
			for i := range v {
				if c == 0 {
					continue
				}
				v[i] = float64(rnd.IntN(4))
				if dt == 0 && c != 1 {
					v[i] = 0.1*float64(rnd.IntN(4)) + 0.037*float64(rnd.IntN(4))
				} else if dt == 0 {
					v[i] *= whole
				}
			}
			return v
		}
		every := 0.1
		if dt > 0 {
			every = dt
		}
		in, out := delays(m, every), delays(p, every)
		var tau []float64
		if err := s.SetInputDelay(in); err != nil {
			panic(err)
		}
		if err := s.SetOutputDelay(out); err != nil {
			panic(err)
		}
		if c == 4 {
			// Two samples in a loop inside the model.
			tau = []float64{2}
			blk := func(r, c int) *mat.Dense { return mat.NewDense(r, c, random(rnd, r*c)) }
			d22 := blk(1, 1)
			d22.Scale(0.2, d22)
			b2 := blk(n, 1)
			b2.Scale(0.2, b2)
			if err := s.SetInternalDelay(tau, b2, blk(1, n), blk(p, 1), blk(1, m), d22); err != nil {
				panic(err)
			}
			b = append(b, b2.RawMatrix().Data...)
			l := s.LFT
			cc = append(cc, l.C2.RawMatrix().Data...)
			d = append(append(append(d, l.D12.RawMatrix().Data...), l.D21.RawMatrix().Data...), d22.RawMatrix().Data...)
		}
		x0, u := random(rnd, n), random(rnd, steps*m)
		t := make([]float64, steps)
		for k := range t {
			t[k] = float64(k) * every
		}
		byTime := func(r *controlsys.TimeResponse) string {
			rows, cols := r.Y.Dims()
			var v []float64
			for k := range cols {
				if k%max(cols/25, 1) != 0 && k != cols-1 {
					continue
				}
				for i := range rows {
					v = append(v, r.Y.At(i, k))
				}
			}
			return floats(v)
		}
		forced := must(controlsys.Lsim(s, mat.NewDense(steps, m, u), t, mat.NewVecDense(n, x0)))
		var y []float64
		for k := range steps {
			for i := range p {
				y = append(y, forced.Y.At(i, k))
			}
		}
		step, impulse := must(controlsys.Step(s, 0)), must(controlsys.Impulse(s, 0))
		free := must(controlsys.Initial(s, mat.NewVecDense(n, x0), 0))
		last := func(r *controlsys.TimeResponse) string { return float(r.T[len(r.T)-1]) }
		f.add(float(dt), floats(a), floats(b), floats(cc), floats(d), floats(in), floats(out), floats(tau),
			floats(x0), floats(u), float(every), floats(y),
			strconv.Itoa(len(step.T)), last(step), byTime(step),
			strconv.Itoa(len(impulse.T)), last(impulse), byTime(impulse),
			strconv.Itoa(len(free.T)), last(free), byTime(free))
	}
	return f
}
