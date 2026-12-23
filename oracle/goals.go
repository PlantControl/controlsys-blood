package main

import (
	"context"
	"math"
	"math/rand/v2"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// aimedFixtures records the value of every kind of goal for stable loops with the controller k (I + (1/s or dt/(z-1)) I), in the order of
// the Blood test, and the gains and scores a grid search over k in [0.2, 2] finds for one channel.
func aimedFixtures() *file {
	f := &file{
		path: "../controlsys/aimed_fixtures_tests.blood", namespace: "controlsys", typ: "Aimed", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"n: u64", "m: u64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "dt: f64", "k: f64", "values: Vec<f64>", "best: f64", "soft: f64", "hard: f64"},
	}
	rnd := rand.New(rand.NewPCG(301, 302))
	const n = 3
	for c := range 8 {
		m, dt := 1+c/2%2, 0.0
		if c%2 == 1 {
			dt = 0.1
		}
		a, b, cc := random(rnd, n*n), random(rnd, n*m), random(rnd, m*n)
		for i := range n {
			a[i*n+i] -= 3
		}
		g := must(controlsys.New(mat.NewDense(n, n, a), mat.NewDense(n, m, b), mat.NewDense(m, n, cc), mat.NewDense(m, m, nil), 0))
		if dt > 0 {
			g = must(g.C2D(dt, controlsys.C2DOptions{}))
		}
		loopWith := func(k float64) *controlsys.GeneralizedClosedLoop {
			ci, integ, one := mat.NewDense(m, m, nil), mat.NewDense(m, m, nil), mat.NewDense(m, m, nil)
			for i := range m {
				ci.Set(i, i, k)
				one.Set(i, i, 1)
				if dt > 0 {
					one.Set(i, i, dt)
					integ.Set(i, i, 1)
				}
			}
			con := must(controlsys.New(integ, one, ci, mat.DenseCopyOf(ci), dt))
			return must(controlsys.NewGeneralizedClosedLoop("loop", g, must(controlsys.FixedBlock(con)), "u"))
		}
		k := 0.2 + 0.1*float64(c)
		loop := loopWith(k)
		if !must(must(loop.ClosedLoop("u")).IsStable()) {
			continue
		}
		lag := must(controlsys.New(mat.NewDense(1, 1, []float64{-2}), mat.NewDense(1, 1, []float64{1}), mat.NewDense(1, 1, []float64{3}), mat.NewDense(1, 1, []float64{0.5}), 0))
		if dt > 0 {
			lag = must(lag.C2D(dt, controlsys.C2DOptions{}))
		}
		wide := make([]float64, m*m)
		for i := range m {
			wide[i*m+i] = 1 + float64(i)
		}
		weight := must(controlsys.NewGain(mat.NewDense(m, m, wide), dt))
		goals := []controlsys.TuningGoal{
			must(controlsys.NewTrackingGoal("u", "u", 2, 0.01, 1.5)),
			must(controlsys.NewGainGoal("u", "u", 1.7)),
			must(controlsys.NewWeightedGainGoal("u", "u", weight, weight)),
			must(controlsys.NewRejectionGoal("u", lag)),
			must(controlsys.NewSensitivityGoal("u", lag)),
			must(controlsys.NewLoopShapeGoal("u", lag, 0.2)),
			must(controlsys.NewLoopShapeGoalWc("u", []float64{0.5, 3})),
			must(controlsys.NewLoopShapeGoalWc("u", []float64{1})),
			must(controlsys.NewPolesGoal("", 0.3, 0.4, 50)),
			must(controlsys.NewOvershootGoal("u", "u", 20)),
		}
		if m == 1 {
			goals = append(goals, must(controlsys.NewMarginsGoal("u", 6, 40)))
		}
		var values []float64
		for _, goal := range goals {
			if goal.Type() != controlsys.TuningGoalPoles && goal.Type() != controlsys.TuningGoalOvershoot && goal.Type() != controlsys.TuningGoalMargins {
				goal = must(goal.WithFocus(0.02, 25))
			}
			values = append(values, must(goal.Evaluate(loop)).Value)
		}
		best, soft, hard := 0.0, 0.0, 0.0
		if m == 1 && dt == 0 {
			block := must(controlsys.NewTunableGainFrom("K", mat.NewDense(1, 1, []float64{0.2})))
			for _, p := range block.FreeParameters() {
				if err := p.SetBounds(0.2, 2); err != nil {
					panic(err)
				}
			}
			tuned := must(controlsys.NewGeneralizedClosedLoop("loop", g, block, "u"))
			track := must(must(controlsys.NewTrackingGoal("u", "u", 2, 0.01, 1.5)).WithFocus(0.02, 25))
			res, err := controlsys.Systune(context.Background(), tuned, []controlsys.TuningGoal{track}, []controlsys.TuningGoal{must(controlsys.NewPolesGoal("", 2.5, 0.9, math.Inf(1)))}, &controlsys.SystuneOptions{GridPoints: 7})
			if res == nil {
				panic(err)
			}
			soft, hard = res.Score, res.HardScore
			for _, v := range res.Parameters {
				best = v
			}
		}
		f.add(float(float64(n))[:1], float(float64(m))[:1], floats(a), floats(b), floats(cc), float(dt), float(k), floats(values), float(best), float(soft), float(hard))
	}
	return f
}
