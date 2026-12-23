package main

import (
	"math"
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func dense(m *mat.Dense) string {
	if m == nil {
		return "[]"
	}
	r, c := m.Dims()
	xs := make([]float64, 0, r*c)
	for i := range r {
		xs = append(xs, mat.Row(nil, i, m)...)
	}
	return floats(xs)
}

func model(s *controlsys.System) []string {
	return []string{dense(s.A), dense(s.B), dense(s.C), dense(s.D)}
}

func eye(n int, by float64) *mat.Dense {
	m := mat.NewDense(n, n, nil)
	for i := range n {
		m.Set(i, i, by*float64(i+1))
	}
	return m
}

// controlFixtures records what Go controlsys computes for each plant. Results it refuses are empty.
func controlFixtures() *file {
	f := &file{
		path: "../controlsys/plant_fixtures_tests.blood", namespace: "controlsys", typ: "Plant", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"name: str", "n: u64", "m: u64", "p: u64", "dt: f64", "stable: bool",
			"a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "re: Vec<f64>", "im: Vec<f64>", "dc: Vec<f64>",
			"ka: Vec<f64>", "kb: Vec<f64>", "kc: Vec<f64>", "kd: Vec<f64>",
			"loop_a: Vec<f64>", "loop_b: Vec<f64>", "loop_c: Vec<f64>", "loop_d: Vec<f64>",
			"series_a: Vec<f64>", "series_b: Vec<f64>", "series_c: Vec<f64>", "series_d: Vec<f64>",
			"zoh_a: Vec<f64>", "zoh_b: Vec<f64>",
			"tustin_a: Vec<f64>", "tustin_b: Vec<f64>", "tustin_c: Vec<f64>", "tustin_d: Vec<f64>",
			"wc: Vec<f64>", "wo: Vec<f64>", "zoh_wc: Vec<f64>", "zoh_wo: Vec<f64>", "x: Vec<f64>", "gain: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(21, 22))
	add := func(name string, n, m, p int, dt float64, a, b, c, d []float64) {
		s := must(controlsys.NewFromSlices(n, m, p, a, b, c, d, 0))
		k := must(controlsys.NewFromSlices(2, p, m, random(rnd, 4), random(rnd, 2*p), random(rnd, 2*m), random(rnd, p*m), 0))
		stable := must(s.IsStable())
		var re, im []float64
		for _, z := range must(s.Poles()) {
			re, im = append(re, real(z)), append(im, imag(z))
		}
		zoh := must(s.C2D(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodZOH}))
		var dc, wc, wo, dwc, dwo *mat.Dense
		if stable {
			dc = must(s.DCGain())
			wc, wo = must(controlsys.Gram(s, controlsys.GramControllability)), must(controlsys.Gram(s, controlsys.GramObservability))
			dwc, dwo = must(controlsys.Gram(zoh, controlsys.GramControllability)), must(controlsys.Gram(zoh, controlsys.GramObservability))
		}
		lqr := must(controlsys.Lqr(s.A, s.B, eye(n, 1), eye(m, 0.5), nil))
		v := []string{str(name), strconv.Itoa(n), strconv.Itoa(m), strconv.Itoa(p), float(dt), strconv.FormatBool(stable)}
		v = append(append(v, model(s)...), floats(re), floats(im), dense(dc))
		v = append(append(v, model(k)...), model(must(controlsys.Feedback(s, k, -1)))...)
		v = append(append(v, model(must(controlsys.Series(s, k)))...), dense(zoh.A), dense(zoh.B))
		v = append(v, model(must(s.C2D(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodTustin})))...)
		f.add(append(v, dense(wc), dense(wo), dense(dwc), dense(dwo), dense(lqr.X), dense(lqr.K))...)
	}
	add("oscillator", 2, 1, 1, 0.1, []float64{0, 1, -4, -0.4}, []float64{0, 1}, []float64{1, 0}, []float64{0})
	add("double integrator", 2, 1, 1, 0.5, []float64{0, 1, 0, 0}, []float64{0, 1}, []float64{1, 0}, []float64{0})
	add("stiff", 3, 1, 2, 0.01, []float64{-1, 1, 0, 0, -100, 1000, 0, 0, -1e4}, []float64{0, 0, 1e4}, []float64{1, 0, 0, 0, 1, 0}, []float64{0, 0})
	add("integrator and lag", 3, 2, 2, 0.2, []float64{0, 1, 0, 0, -2, 1, 0, 0, -5}, []float64{0, 1, 1, 0, 0, 2}, []float64{1, 0, 0, 0, 0, 1}, []float64{0, 0, 0, 0.5})
	add("random unstable", 5, 2, 3, 0.05, random(rnd, 25), random(rnd, 10), random(rnd, 15), random(rnd, 6))
	a := random(rnd, 64)
	for i := range 8 {
		a[i*9] -= 1.5 * math.Sqrt(8)
	}
	add("random stable", 8, 3, 2, 0.1, a, random(rnd, 24), random(rnd, 16), random(rnd, 6))
	return f
}
