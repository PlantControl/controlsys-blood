package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// fittedFixtures records models converted by matching poles and zeros and by least-squares fits.
func fittedFixtures() *file {
	f := &file{
		path: "../controlsys/fitted_fixtures_tests.blood", namespace: "controlsys", typ: "Single", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"n: u64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: f64", "dt: f64", "omega: Vec<f64>", "matched: Vec<f64>", "order: u64", "rms: f64", "worst: f64"},
	}
	rnd := rand.New(rand.NewPCG(191, 192))
	for c := range 6 {
		n := []int{1, 2, 3, 4, 3, 5}[c]
		a := random(rnd, n*n)
		for i := range n {
			a[i*(n+1)] -= 2
		}
		if c == 4 {
			// An integrator.
			for i := range n {
				a[i*n] = 0
			}
		}
		d, dt, order := 0.0, []float64{0.1, 0.3, 0.5, 0.2, 0.2, 0.4}[c], []int{1, 2, 3, 4, 3, 3}[c]
		if c == 2 {
			d = 0.7
		}
		b, cc := random(rnd, n), random(rnd, n)
		s := must(controlsys.NewFromSlices(n, 1, 1, a, b, cc, []float64{d}, 0))
		omega := []float64{0.1, 0.8, 2, 5}
		r := must(must(s.C2D(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodMatched})).FreqResponse(omega))
		var out []float64
		for _, z := range r.Data {
			out = append(out, real(z), imag(z))
		}
		_, fit, err := s.C2DFit(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodLeastSquares, FitOrder: order})
		if err != nil {
			panic(err)
		}
		f.add(strconv.Itoa(n), floats(a), floats(b), floats(cc), float(d), float(dt), floats(omega), floats(out), strconv.Itoa(order), float(fit.RMSRelativeError), float(fit.MaxRelativeError))
	}
	return f
}
