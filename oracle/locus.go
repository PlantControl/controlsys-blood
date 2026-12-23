package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// locusFixtures records the Nyquist counts and curve, and the root locus, of single loops.
func locusFixtures() *file {
	f := &file{
		path: "../controlsys/locus_fixtures_tests.blood", namespace: "controlsys", typ: "Curve", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"n: u64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: f64", "dt: f64", "delay: f64", "omega: Vec<f64>",
			"curve: Vec<f64>", "encirclements: i64", "open: u64", "closed: u64", "gains: Vec<f64>", "poles: Vec<f64>",
			"breaks: Vec<f64>", "asymptotes: Vec<f64>", "centroid: f64", "departures: Vec<f64>", "arrivals: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(201, 202))
	for c := range 14 {
		n := 2 + c%3
		a, b, cc := random(rnd, n*n), random(rnd, n), random(rnd, n)
		d, dt, delay := 0.0, 0.0, 0.0
		for i := range n {
			cc[i] *= 4
			if c%4 == 1 {
				a[i*n] = 0
			}
		}
		if c%5 == 2 {
			d = 0.4
		}
		if c%3 == 2 {
			dt = 0.5
			if c%4 == 1 {
				a[0] = 1
			}
		}
		if c%2 == 1 {
			delay = 1
			if dt == 0 {
				delay = 0.3
			}
		}
		s := must(controlsys.NewFromSlices(n, 1, 1, a, b, cc, []float64{d}, dt))
		if delay != 0 {
			if err := s.SetInputDelay([]float64{delay}); err != nil {
				panic(err)
			}
		}
		omega := []float64{0.2, 1, 3, 6}
		q := must(s.Nyquist(omega, 0))
		var curve []float64
		for _, z := range q.Contour {
			curve = append(curve, real(z), imag(z))
		}
		gains := []float64{0, 0.1, 0.5, 2}
		bare := must(controlsys.NewFromSlices(n, 1, 1, a, b, cc, []float64{d}, dt))
		l := must(controlsys.RootLocus(bare, gains))
		var poles, breaks []float64
		for k := range gains {
			for _, br := range l.Branches {
				poles = append(poles, real(br[k]), imag(br[k]))
			}
		}
		for _, z := range l.Breakaway {
			breaks = append(breaks, real(z))
		}
		centroid, _ := l.AsymptoteCentroid()
		f.add(strconv.Itoa(n), floats(a), floats(b), floats(cc), float(d), float(dt), float(delay), floats(omega), floats(curve),
			strconv.Itoa(q.Encirclements), strconv.Itoa(q.RHPPoles), strconv.Itoa(q.RHPZerosCL), floats(gains), floats(poles),
			floats(breaks), floats(l.AsymptoteAngles), float(centroid), floats(l.DepartureAngles), floats(l.ArrivalAngles))
	}
	return f
}
