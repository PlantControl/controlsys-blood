package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v2/controlsys/v2"
)

// rationalFixtures records models with one input and output as transfer functions with a monic denominator.
func rationalFixtures() *file {
	f := &file{
		path: "../controlsys/rational_fixtures_tests.blood", namespace: "controlsys", typ: "Rational", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"n: u64", "dt: f64", "a: Vec<f64>", "b: Vec<f64>", "c: Vec<f64>", "d: Vec<f64>", "num: Vec<f64>", "den: Vec<f64>", "gain: f64"},
	}
	rnd := rand.New(rand.NewPCG(191, 192))
	for c := range 8 {
		n, dt, d := 1+c, 0.0, random(rnd, 1)
		if c%2 == 1 {
			dt, d[0] = 0.1, 0
		}
		a, b, o := random(rnd, n*n), random(rnd, n), random(rnd, n)
		if dt > 0 {
			for i := range a {
				a[i] *= 0.4
			}
		}
		s := must(controlsys.NewFromSlices(n, 1, 1, a, b, o, d, dt))
		tf := must(s.TransferFunction(nil)).TF
		num, den := append([]float64{}, tf.Num[0][0]...), append([]float64{}, tf.Den[0]...)
		for len(num) > 0 && num[0] == 0 {
			num = num[1:]
		}
		lead := den[0]
		for i := range num {
			num[i] /= lead
		}
		for i := range den {
			den[i] /= lead
		}
		f.add(strconv.Itoa(n), float(dt), floats(a), floats(b), floats(o), floats(d), floats(num), floats(den),
			float(must(s.ZPKModel(nil)).ZPK.Gain[0][0]))
	}
	return f
}
