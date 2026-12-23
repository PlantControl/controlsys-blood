package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// passivityFixtures records passivity over a grid.
func passivityFixtures() *file {
	f := &file{
		path: "../controlsys/passivity_fixtures_tests.blood", namespace: "controlsys", typ: "Hermitian", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"m: u64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "dt: f64", "omega: Vec<f64>", "passive: bool", "least: f64", "at: f64"},
	}
	rnd := rand.New(rand.NewPCG(221, 222))
	for c := range 9 {
		m, dt := 1+c%3, 0.0
		a, b, cc, d := random(rnd, 9), random(rnd, 3*m), random(rnd, 3*m), random(rnd, m*m)
		for i := range a {
			a[i] *= 0.4
			if c%2 == 0 && i%4 == 0 {
				a[i] -= 2
			}
		}
		if c%2 == 1 {
			dt = 0.5
		}
		if c < 6 {
			for i := range m {
				d[i*(m+1)] += 3
			}
		}
		s := must(controlsys.NewFromSlices(3, m, m, a, b, cc, d, dt))
		omega := []float64{0, 0.3, 1, 2, 6}
		r := must(controlsys.SampledPassive(s, &controlsys.PassivityOptions{Omega: omega}))
		f.add(strconv.Itoa(m), floats(a), floats(b), floats(cc), floats(d), float(dt), floats(omega), strconv.FormatBool(r.Passive()), float(r.MinHermitianPart), float(r.Frequency))
	}
	return f
}
