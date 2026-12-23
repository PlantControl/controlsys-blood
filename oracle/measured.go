package main

import (
	"math"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// measuredFixtures records what Go reads from sampled loops: num/den, their margins nearest zero and their encirclements of -1.
func measuredFixtures() *file {
	f := &file{
		path: "../controlsys/measured_fixtures_tests.blood", namespace: "controlsys", typ: "Sampled", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"num: Vec<f64>", "den: Vec<f64>", "omega: Vec<f64>", "gain: f64", "gain_at: f64", "phase: f64", "phase_at: f64", "turns: i64"},
	}
	for _, c := range [][2][]float64{
		{{4}, {1, 3, 2, 0}}, {{10}, {1, 3, 2, 0}}, {{20}, {1, 3, 3, 1}}, {{3, 3}, {1, 2, 0, 0}}, {{2, 1}, {1, 1, -2}}, {{1, 2, 40}, {1, 1, 9, 2, 0}},
	} {
		tf := &controlsys.TransferFunc{Num: [][][]float64{{c[0]}}, Den: [][]float64{c[1]}}
		omega := make([]float64, 80)
		for i := range omega {
			omega[i] = math.Pow(10, -2+4*float64(i)/79)
		}
		frd := must(must(tf.StateSpace()).Sys.FRD(omega))
		m := must(controlsys.FRDMargin(frd))
		n := must(frd.Nyquist())
		wg, _ := m.PhaseCrossover()
		wp, _ := m.GainCrossover()
		at := func(v float64) string {
			if math.IsInf(v, 0) || math.IsNaN(v) {
				return "-1.0"
			}
			return float(v)
		}
		f.add(floats(c[0]), floats(c[1]), floats(omega), at(m.GainMargin), at(wg), at(m.PhaseMargin), at(wp), strconv.Itoa(n.Encirclements))
	}
	return f
}
