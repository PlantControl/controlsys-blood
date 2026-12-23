package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// covariance returns a random positive definite matrix.
func covariance(rnd *rand.Rand, n int) *mat.Dense {
	x := mat.NewDense(n, n, random(rnd, n*n))
	var out mat.Dense
	out.Mul(x, x.T())
	for i := range n {
		out.Set(i, i, out.At(i, i)+0.5)
	}
	return mat.DenseCopyOf(&out)
}

// estimateFixtures records filters and LQG controllers. task is 0 for a regulator, 1 to track with [r; y] and 2 with r - y.
func estimateFixtures() *file {
	f := &file{
		path: "../controlsys/estimate_fixtures_tests.blood", namespace: "controlsys", typ: "Filtered", source: "controlsys v2.5.2-0.20261217",
		fields: []string{
			"a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "dt: f64", "qn: Vec<f64>", "rn: Vec<f64>", "nn: Vec<f64>", "gain: Vec<f64>", "x: Vec<f64>",
			"sampled: Vec<f64>", "cost: Vec<f64>", "noise: Vec<f64>", "weight: Vec<f64>", "task: u64", "now: bool", "ca: Vec<f64>", "cb: Vec<f64>", "cc: Vec<f64>", "cd: Vec<f64>",
		},
	}
	rnd := rand.New(rand.NewPCG(231, 232))
	const n, m, p = 3, 2, 2
	for c := range 9 {
		a, b, cc, d := random(rnd, n*n), random(rnd, n*m), random(rnd, p*n), random(rnd, p*m)
		dt, task, now := 0.0, c%3, c >= 6
		if c >= 3 {
			dt = 0.2
		}
		for i := range d {
			d[i] *= 0.3
		}
		s := must(controlsys.NewFromSlices(n, m, p, a, b, cc, d, dt))
		joint := covariance(rnd, m+p)
		sub := func(x *mat.Dense, i, j, r, c int) *mat.Dense { return mat.DenseCopyOf(x.Slice(i, i+r, j, j+c)) }
		qn, nn, rn := sub(joint, 0, 0, m, m), sub(joint, 0, m, m, p), sub(joint, m, m, p, p)
		k := must(controlsys.Kalman(s, qn, rn, nn, nil))
		var sampled []float64
		if dt == 0 {
			s0 := must(controlsys.NewFromSlices(n, m, p, a, b, cc, make([]float64, p*m), 0))
			sampled = must(controlsys.Kalmd(s0, qn, rn, 0.3, nil)).K.RawMatrix().Data
		}
		cost, noise, weight := covariance(rnd, n+m), covariance(rnd, n+p), covariance(rnd, p)
		opts := &controlsys.LqgOpts{Current: now, OneDOF: task == 2}
		if task > 0 {
			opts.QI = weight
		}
		l := must(controlsys.Lqg(s, cost, noise, opts))
		f.add(floats(a), floats(b), floats(cc), floats(d), float(dt), dense(qn), dense(rn), dense(nn), dense(k.K), dense(k.X), floats(sampled), dense(cost), dense(noise), dense(weight),
			strconv.Itoa(task), strconv.FormatBool(now), dense(l.Controller.A), dense(l.Controller.B), dense(l.Controller.C), dense(l.Controller.D))
	}
	return f
}
