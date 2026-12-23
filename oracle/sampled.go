package main

import (
	"math/rand/v2"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// sampledFixtures records the responses of models sampled with delays that end between samples.
func sampledFixtures() *file {
	f := &file{
		path: "../controlsys/fractional_fixtures_tests.blood", namespace: "controlsys", typ: "Fractional", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "input: Vec<f64>", "output: Vec<f64>", "path: Vec<f64>",
			"looped: bool", "omega: Vec<f64>", "held: Vec<f64>", "ramped: Vec<f64>", "filtered: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(171, 172))
	const n, m = 3, 2
	for c := range 4 {
		v := [][]float64{random(rnd, n*n), random(rnd, n*m), random(rnd, m*n), random(rnd, m*m)}
		for i := range n {
			v[0][i*(n+1)] -= 2
		}
		for i := range v[3] {
			v[3][i] *= 0.2
		}
		looped := c >= 2
		in, out, path := []float64{0.24, 0.07}, []float64{0.13, 0}, make([]float64, m*m)
		if c == 1 {
			path = []float64{0, 0.31, 0.05, 0.1}
		}
		if c == 3 {
			in, out = []float64{0.2, 0.3}, []float64{0, 0.1}
		}
		s := must(controlsys.NewFromSlices(n, m, m, v[0], v[1], v[2], v[3], 0))
		for _, err := range []error{s.SetInputDelay(in), s.SetOutputDelay(out), s.SetDelay(mat.NewDense(m, m, append([]float64(nil), path...)))} {
			if err != nil {
				panic(err)
			}
		}
		if looped {
			gain := must(controlsys.NewGain(mat.NewDense(m, m, []float64{0.5, 0.1, 0, 0.4}), 0))
			s = must(controlsys.Feedback(s, gain, -1))
		}
		omega := []float64{0, 0.3, 2, 9, 25}
		response := func(opts controlsys.C2DOptions) string {
			r := must(must(s.C2D(0.1, opts)).FreqResponse(omega))
			var out []float64
			for _, z := range r.Data {
				out = append(out, real(z), imag(z))
			}
			return floats(out)
		}
		f.add(float(0.1), floats(v[0]), floats(v[1]), floats(v[2]), floats(v[3]), floats(in), floats(out), floats(path), map[bool]string{true: "true", false: "false"}[looped], floats(omega),
			response(controlsys.C2DOptions{Method: controlsys.C2DMethodZOH}), response(controlsys.C2DOptions{Method: controlsys.C2DMethodFOH}),
			response(controlsys.C2DOptions{Method: controlsys.C2DMethodTustin, ThiranOrder: 2, DelayModeling: controlsys.C2DDelayModelingState}))
	}
	return f
}
