package main

import (
	"context"
	"log"

	"plantcontrol.org/v2/controlsys/v2"
)

// pidFixtures records Pidtune and TunePID designs. Gains are p, i, d, filter; empty where Go controlsys has no design.
func pidFixtures() *file {
	f := &file{
		path: "../controlsys/pid_fixtures_tests.blood", namespace: "controlsys", typ: "Tuning", source: "controlsys v2.6.0",
		fields: []string{
			"num: Vec<f64>", "den: Vec<f64>", "dt: f64", "delay: f64", "kind: PidKind", "crossover: f64", "margin: f64", "placed: Vec<f64>", "found: Vec<f64>", "best: Vec<f64>",
		},
	}
	plants := []struct {
		num, den  []float64
		dt, delay float64
		wc, pm    float64
	}{
		{[]float64{1}, []float64{1, 3, 3, 1}, 0, 0, 0.6, 60},
		{[]float64{0.5, 1}, []float64{1, 1.2, 2.5, 1}, 0, 0, 1, 45},
		{[]float64{3.220831505570417}, []float64{1, 0.2825729648756968}, 0.1, 0, 3, 60},
		{[]float64{1}, []float64{1, 1.01, .01}, 0, 0, 0.5, 60},
		{[]float64{0.1}, []float64{1, -0.9}, 0.1, 3, 1, 60},
		{[]float64{0.01, 0.009}, []float64{1, -1.8, 0.81}, 0.01, 0, 10, 60},
		{[]float64{-2}, []float64{10, 1}, 0, 1.5, 0.3, 60},
		{[]float64{1}, []float64{1, -1}, 0, 0, 3, 60},
		{[]float64{1}, []float64{1, 1, 0}, 0, 0, 0.7, 50},
		// Unstable, alone and with a lag, a delay, an integrator, a negative gain or a sample time.
		{[]float64{2}, []float64{1, 1, -2}, 0, 0, 4, 45},
		{[]float64{1}, []float64{1, -1}, 0, 0.1, 3, 45},
		{[]float64{-1}, []float64{1, -0.5}, 0, 0, 2, 60},
		{[]float64{1, 2}, []float64{1, -1, 0}, 0, 0, 5, 45},
		{[]float64{1}, []float64{1, -0.4, 4}, 0, 0, 6, 45},
		{[]float64{1}, []float64{1, 0, -1}, 0, 0, 4, 45},
		{[]float64{0.1}, []float64{1, -1.1}, 0.1, 0, 4, 45},
		{[]float64{0.1}, []float64{1, -1.1}, 0.1, 1, 3, 40},
		// Integrators with a gain far from 1, and with a delay.
		{[]float64{1e-6}, []float64{10, 11, 1, 0}, 0, 0, 0.05, 60},
		{[]float64{-1e4}, []float64{1, -1.9, 0.9}, 0.1, 0, 0.5, 60},
		{[]float64{1}, []float64{1, 1, 0}, 0, 2, 0.2, 60},
	}
	kinds := []string{"P", "I", "PI", "PD", "PDF", "PID", "PIDF"}
	for _, p := range plants {
		for _, kind := range kinds {
			tf := &controlsys.TransferFunc{Num: [][][]float64{{p.num}}, Den: [][]float64{p.den}, Dt: p.dt}
			g := must(tf.StateSpace()).Sys
			if p.delay > 0 {
				if err := g.SetInputDelay([]float64{p.delay}); err != nil {
					log.Fatal(err)
				}
			}
			typ := controlsys.PidtuneType(kind)
			gains := func(k *controlsys.PID, err error) []float64 {
				if err != nil {
					return nil
				}
				return []float64{k.Kp, k.Ki, k.Kd, k.Tf}
			}
			var opts *controlsys.PidtuneOptions
			if p.pm != 60 {
				opts = &controlsys.PidtuneOptions{PhaseMargin: p.pm}
			}
			placed := gains(controlsys.Pidtune(g, typ, p.wc, opts))
			found := gains(controlsys.Pidtune(g, typ, 0, opts))
			var best []float64
			tune := controlsys.PIDTuningOptions{CrossoverFrequency: p.wc, PhaseMargin: p.pm, DFormula: controlsys.BackwardEuler}
			if r, err := controlsys.TunePID(context.Background(), g, typ, tune); err == nil {
				k := r.Controller
				best = []float64{k.Kp, k.Ki, k.Kd, k.Tf}
			}
			f.add(
				floats(p.num), floats(p.den), float(p.dt), float(p.delay), "."+kind, float(p.wc), float(p.pm), floats(placed), floats(found), floats(best),
			)
		}
	}
	return f
}
