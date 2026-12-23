package main

import (
	"math/rand/v2"

	"plantcontrol.org/v2/controlsys/v2"
)

// convertFixtures records models converted between continuous and discrete time, each as A, B, C and D in turn.
func convertFixtures() *file {
	f := &file{
		path: "../controlsys/convert_fixtures_tests.blood", namespace: "controlsys", typ: "Converted", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "ramp: Vec<f64>", "ramp_states: Vec<f64>",
			"impulse: Vec<f64>", "warped: Vec<f64>", "warped_states: Vec<f64>", "resampled: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(161, 162))
	all := func(s *controlsys.System) string {
		var v []float64
		for _, m := range []interface {
			Dims() (int, int)
			At(int, int) float64
		}{s.A, s.B, s.C, s.D} {
			r, c := m.Dims()
			for i := range r {
				for j := range c {
					v = append(v, m.At(i, j))
				}
			}
		}
		return floats(v)
	}
	const n, m, p = 4, 2, 2
	for c := range 4 {
		dt := []float64{0.1, 0.5, 0.02, 1}[c]
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, 0))
		ramp, rampMap, err := s.C2DMap(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodFOH})
		if err != nil {
			panic(err)
		}
		warp := controlsys.C2DOptions{Method: controlsys.C2DMethodTustin, PrewarpFrequency: 2}
		warped, warpMap, err := s.C2DMap(dt, warp)
		if err != nil {
			panic(err)
		}
		held := must(s.C2D(dt, controlsys.C2DOptions{}))
		f.add(float(dt), floats(a), floats(b), floats(cc), floats(d), all(ramp), dense(rampMap),
			all(must(s.C2D(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodImpulse}))), all(warped), dense(warpMap),
			all(must(held.D2D(dt*0.7, controlsys.D2DOptions{}))))
	}
	return f
}
