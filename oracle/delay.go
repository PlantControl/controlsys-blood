package main

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// delayFixtures records the delays Go controlsys gives connected and discretized models.
func delayFixtures() *file {
	f := &file{
		path: "../controlsys/delay_fixtures_tests.blood", namespace: "controlsys", typ: "Delayed", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"n: u64", "input: Vec<f64>", "output: Vec<f64>", "path: Vec<f64>", "input2: Vec<f64>", "output2: Vec<f64>", "path2: Vec<f64>",
			"series_total: Vec<f64>", "series_inside: bool",
			"parallel_input: Vec<f64>", "parallel_output: Vec<f64>", "parallel_total: Vec<f64>", "parallel_inside: bool",
			"dt: f64", "samples: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(81, 82))
	add := func(dt float64, in, out, path, in2, out2, path2 []float64) {
		n := len(in)
		model := func(in, out, path []float64) *controlsys.System {
			s := must(controlsys.NewFromSlices(1, n, n, []float64{-1}, random(rnd, n), random(rnd, n), random(rnd, n*n), 0))
			for _, err := range []error{s.SetInputDelay(in), s.SetOutputDelay(out), s.SetDelay(mat.NewDense(n, n, slices.Clone(path)))} {
				if err != nil {
					panic(err)
				}
			}
			return s
		}
		s, t := model(in, out, path), model(in2, out2, path2)
		total := func(s *controlsys.System) (string, string) {
			if s.HasInternalDelay() {
				return "[]", "true"
			}
			return dense(must(s.TotalDelay())), "false"
		}
		series, seriesInside := total(must(controlsys.Series(s, t)))
		sum := must(controlsys.Parallel(s, t))
		parallel, parallelInside := total(sum)
		z := must(s.C2D(dt, controlsys.C2DOptions{Method: controlsys.C2DMethodZOH}))
		f.add(strconv.Itoa(n), floats(in), floats(out), floats(path), floats(in2), floats(out2), floats(path2),
			series, seriesInside, floats(sum.InputDelay), floats(sum.OutputDelay), parallel, parallelInside, float(dt), dense(must(z.TotalDelay())))
	}
	add(0.1, []float64{0.3}, []float64{0.7}, []float64{1.1}, []float64{0.2}, []float64{0}, []float64{0.1})
	add(0.1, []float64{0.3}, []float64{0.7}, []float64{1.1}, []float64{0.6}, []float64{0.9}, []float64{0.6})
	add(0.5, []float64{1, 2}, []float64{0.5, 0.5}, []float64{0, 1, 0, 1}, []float64{1.5, 1.5}, []float64{3, 0}, []float64{2, 2, 0, 0})
	add(0.5, []float64{1, 2}, []float64{0.5, 1}, []float64{0, 0, 0, 0}, []float64{1.5, 1}, []float64{3, 0}, []float64{0, 0, 0, 0})
	add(0.5, []float64{1, 2}, []float64{0.5, 1}, []float64{0, 0, 0, 0}, []float64{0, 1}, []float64{1.5, 2}, []float64{0, 0, 0, 0})
	add(0.25, []float64{1, 2}, []float64{0.5, 1}, []float64{0.25, 0, 0, 0.5}, []float64{0, 1}, []float64{1.5, 2}, []float64{0, 0, 0, 0})
	return f
}
