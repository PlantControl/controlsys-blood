package main

import (
	"math/rand/v2"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// normsFixtures records H2 and H-infinity norms and output covariances.
func normsFixtures() *file {
	f := &file{
		path: "../controlsys/norms_fixtures_tests.blood", namespace: "controlsys", typ: "Norms", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "noise: Vec<f64>",
			"h2: f64", "gain: f64", "frequency: f64", "covariance: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(131, 132))
	const n, m, p = 4, 2, 3
	for c := range 6 {
		dt := []float64{0, 0.2}[c%2]
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), make([]float64, p*m)
		for i := range a {
			if dt > 0 {
				a[i] *= 0.25
			} else if i%(n+1) == 0 {
				a[i] -= 2.5
			}
		}
		if dt > 0 {
			d = random(rnd, p*m)
		}
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		h2 := must(controlsys.H2Norm(s))
		w := []float64{2, 0.5, 0.5, 1}
		cov := must(controlsys.Covar(s, mat.NewDense(m, m, append([]float64(nil), w...))))
		if dt == 0 {
			// The peak is asked of a model with direct feedthrough too.
			d = random(rnd, p*m)
			s = must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		}
		gain, omega, err := controlsys.HinfNorm(s)
		if err != nil {
			panic(err)
		}
		f.add(float(dt), floats(a), floats(b), floats(cc), floats(d), floats(w), float(h2), float(gain), float(omega), floats(cov.RawMatrix().Data))
	}
	return f
}
