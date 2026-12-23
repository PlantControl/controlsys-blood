package main

import (
	"math/rand/v2"
	"strconv"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// placeFixtures records gains that place poles: the unique ones of single inputs, and Go's choice for several.
func placeFixtures() *file {
	f := &file{
		path: "../controlsys/place_fixtures_tests.blood", namespace: "controlsys", typ: "Placed", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"n: u64", "m: u64", "a: Vec<f64>", "b: Vec<f64>", "poles: Vec<f64>", "gain: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(171, 172))
	for c := range 6 {
		n, m := []int{3, 5, 5, 6, 4, 8}[c], []int{1, 1, 2, 3, 4, 2}[c]
		a, b := random(rnd, n*n), random(rnd, n*m)
		var poles []complex128
		var flat []float64
		for i := 0; i+1 < n; i += 2 {
			p := complex(-1-float64(i)/2, 0.5+float64(i)/3)
			poles = append(poles, p, complex(real(p), -imag(p)))
		}
		if n%2 == 1 {
			poles = append(poles, -2.5)
		}
		for _, p := range poles {
			flat = append(flat, real(p), imag(p))
		}
		k := must(controlsys.Place(mat.NewDense(n, n, a), mat.NewDense(n, m, b), poles))
		f.add(strconv.Itoa(n), strconv.Itoa(m), floats(a), floats(b), floats(flat), dense(k))
	}
	return f
}
