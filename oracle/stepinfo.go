package main

import (
	"math/rand/v2"

	"plantcontrol.org/v2/controlsys/v2"
)

// stepInfoFixtures records step metrics, by output and then input.
func stepInfoFixtures() *file {
	f := &file{
		path: "../controlsys/step_info_fixtures_tests.blood", namespace: "controlsys", typ: "Stepped", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "end: f64", "info: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(151, 152))
	const n, m, p = 4, 2, 2
	for c := 0; c < 6; {
		dt := []float64{0, 0.2}[c%2]
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		for i := range a {
			if dt > 0 {
				a[i] *= 0.25
			} else if i%(n+1) == 0 {
				a[i] -= 2.5
			}
		}
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		if !must(s.IsStable()) {
			continue
		}
		// Short enough at times that some responses have not settled.
		end := []float64{8, 4, 3}[c%3]
		r := must(controlsys.StepInfoForSystem(s, end, nil))
		var info []float64
		for i := range p {
			for j := range m {
				v := r.Metrics[j*p+i]
				known := func(t float64, ok bool) float64 {
					if ok {
						return t
					}
					return -1
				}
				info = append(info, known(v.RiseTime()), known(v.SettlingTime()), v.Overshoot, v.Undershoot, v.Peak, v.PeakTime, v.SteadyStateValue)
			}
		}
		f.add(float(dt), floats(a), floats(b), floats(cc), floats(d), float(end), floats(info))
		c++
	}
	return f
}
