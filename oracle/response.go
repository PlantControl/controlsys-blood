package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// responseFixtures records frequency responses of delayed models and of their connections.
func responseFixtures() *file {
	f := &file{
		path: "../controlsys/response_fixtures_tests.blood", namespace: "controlsys", typ: "Response", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"dt: f64",
			"a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "input: Vec<f64>", "output: Vec<f64>", "path: Vec<f64>",
			"ka: Vec<f64>", "kb: Vec<f64>", "kc: Vec<f64>", "kd: Vec<f64>", "kinput: Vec<f64>", "koutput: Vec<f64>", "kpath: Vec<f64>",
			"omega: Vec<f64>", "plant: Vec<f64>", "series: Vec<f64>", "parallel: Vec<f64>", "closed: Vec<f64>", "star: Vec<f64>", "wired: Vec<f64>", "absorbed: Vec<f64>", "partly: Vec<f64>", "sigma: Vec<f64>",
			"bode: Vec<f64>", "nichols: Vec<f64>", "grid: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(91, 92))
	const n, m = 3, 2
	for c := range 4 {
		dt := []float64{0, 0, 0.5, 0.1}[c]
		scale := []float64{1, 1, 0.3, 0.3}[c]
		shift := []float64{-2, -2, 0, 0}[c]
		model := func(spread int) (*controlsys.System, [7][]float64) {
			var v [7][]float64
			v[0], v[1], v[2], v[3] = random(rnd, n*n), random(rnd, n*m), random(rnd, m*n), random(rnd, m*m)
			for i := range v[0] {
				v[0][i] *= scale
				if i%(n+1) == 0 {
					v[0][i] += shift
				}
			}
			for i := range v[3] {
				v[3][i] *= 0.2
			}
			delays := func(k int) []float64 {
				d := make([]float64, k)
				for i := range d {
					d[i] = float64(rnd.IntN(4))
					if dt == 0 {
						d[i] *= 0.37
					}
				}
				return d
			}
			v[4], v[5], v[6] = delays(m), delays(m), make([]float64, m*m)
			if spread > 0 {
				v[6] = delays(m * m)
			}
			s := must(controlsys.NewFromSlices(n, m, m, v[0], v[1], v[2], v[3], dt))
			for _, err := range []error{s.SetInputDelay(v[4]), s.SetOutputDelay(v[5]), s.SetDelay(mat.NewDense(m, m, append([]float64(nil), v[6]...)))} {
				if err != nil {
					panic(err)
				}
			}
			return s, v
		}
		s, v := model(c % 2)
		k, w := model(c % 2)
		omega := []float64{0, 0.01, 0.4, 1.3, 3, 6}
		response := func(s *controlsys.System) string {
			r := must(s.FreqResponse(omega))
			var out []float64
			for _, z := range r.Data {
				out = append(out, real(z), imag(z))
			}
			return floats(out)
		}
		sigma, bode, nichols := must(s.Sigma(omega, 0)), must(s.Bode(omega, 0)), must(s.Nichols(omega, 0))
		var sv, db, ni []float64
		for i := range omega {
			for j := range sigma.NSV() {
				sv = append(sv, sigma.At(i, j))
			}
			db = append(db, bode.MagDBAt(i, 1, 0), bode.PhaseAt(i, 1, 0))
			ni = append(ni, nichols.PhaseAt(i, 1, 0))
		}
		links := []controlsys.Junction{{Input: 0, Plus: []int{2}, Minus: []int{1}}, {Input: 2, Plus: []int{0, 0}, Minus: []int{3}}}
		closed := must(controlsys.Feedback(s, k, -1))
		f.add(strconv.FormatFloat(dt, 'f', 1, 64),
			floats(v[0]), floats(v[1]), floats(v[2]), floats(v[3]), floats(v[4]), floats(v[5]), floats(v[6]),
			floats(w[0]), floats(w[1]), floats(w[2]), floats(w[3]), floats(w[4]), floats(w[5]), floats(w[6]),
			floats(omega), response(s), response(must(controlsys.Series(s, k))), response(must(controlsys.Parallel(s, k))),
			response(closed),
			response(must(controlsys.LFT(s, k, controlsys.LFTFeedback{Nu: 1, Ny: 1}))),
			response(must(controlsys.Connect(must(controlsys.BlkDiag(s, k)), links, []int{3, 0}, []int{1, 2, 0}))),
			response(must(closed.AbsorbDelay())), response(must(s.AbsorbDelay(controlsys.AbsorbInput, controlsys.AbsorbIO))), floats(sv), floats(db), floats(ni),
			floats(must(closed.DefaultFrequencyGrid(5))))
	}
	return f
}
