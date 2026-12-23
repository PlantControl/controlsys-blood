package main

import (
	"math"
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// synthesisFixtures records H2 and H-infinity designs.
func synthesisFixtures() *file {
	f := &file{
		path: "../controlsys/synthesis_fixtures_tests.blood", namespace: "controlsys", typ: "Designed", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "dt: f64", "omega: Vec<f64>", "h2: f64", "h2_controller: Vec<f64>", "bound: f64"},
	}
	rnd := rand.New(rand.NewPCG(241, 242))
	const n, m, p = 3, 4, 4
	for c := range 8 {
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		dt := 0.0
		if c%2 == 1 {
			dt = 0.5
		}
		// Two inputs w, two controls; two errors z, two measurements. D11 is left out for the H2 design.
		for i := range 2 {
			d[i*m+2+i] += 2
			d[(2+i)*m+i] += 2
		}
		omega := []float64{0.1, 1, 4}
		if c < 2 {
			d[0], d[1], d[m], d[m+1] = 0, 0, 0, 0
		}
		h2 := func() (float64, []float64) {
			bare := append([]float64(nil), d...)
			if dt == 0 {
				bare[0], bare[1], bare[m], bare[m+1] = 0, 0, 0, 0
			}
			r := must(controlsys.H2Syn(must(controlsys.NewFromSlices(n, m, p, a, b, cc, bare, dt)), 2, 2))
			var out []float64
			for _, z := range must(r.K.FreqResponse(omega)).Data {
				out = append(out, real(z), imag(z))
			}
			return r.Gamma, out
		}
		norm, k := h2()
		r := must(controlsys.HinfSyn(must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt)), 2, 2))
		f.add(floats(a), floats(b), floats(cc), floats(d), float(dt), floats(omega), float(norm), floats(k), float(r.GammaOpt))
	}
	return f
}

// weightFixtures records weights and mixed-sensitivity designs with them.
func weightFixtures() *file {
	f := &file{
		path: "../controlsys/weight_fixtures_tests.blood", namespace: "controlsys", typ: "Weighed", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"low: f64", "frequency: f64", "gain: f64", "high: f64", "dt: f64", "order: u64", "omega: Vec<f64>", "response: Vec<f64>", "mixed: f64", "direct: f64"},
	}
	for c, w := range [][]float64{{100, 1, 1, 0.5, 0, 1}, {0.01, 20, 0.9, 10, 0, 1}, {100, 1, 1, 0, 0, 2}, {0, 3, 2, 5, 0, 3}, {-50, 2, 1, 0.5, 0, 1}, {40, 1, 1, 0.3, 0.2, 2}, {30, 2, 1, 0.4, 0.1, 1}} {
		low, frequency, gain, high, dt, order := w[0], w[1], w[2], w[3], w[4], int(w[5])
		s := must(controlsys.Makeweight(low, []float64{frequency, gain}, high, dt, order))
		omega := []float64{0.1, frequency, 9}
		var out []float64
		for _, z := range must(s.FreqResponse(omega)).Data {
			out = append(out, real(z), imag(z))
		}
		mixed, direct := math.NaN(), 0.0
		if low > high && low > 0 {
			if c%2 == 1 {
				direct = 0.5
			}
			g := must(controlsys.NewFromSlices(2, 1, 1, []float64{0, 1, -4, -0.4}, []float64{0, 1}, []float64{4, 0.5}, []float64{direct}, 0))
			if dt > 0 {
				g = must(g.C2D(dt, controlsys.C2DOptions{}))
			}
			w2 := must(controlsys.NewGain(mat.NewDense(1, 1, []float64{0.1}), dt))
			mixed = must(controlsys.Mixsyn(g, s, w2, nil)).Info.GammaOpt
		}
		m := "-1.0"
		if !math.IsNaN(mixed) {
			m = float(mixed)
		}
		f.add(float(low), float(frequency), float(gain), float(high), float(dt), strconv.Itoa(order), floats(omega), floats(out), m, float(direct))
	}
	return f
}
