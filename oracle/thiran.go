package main

import "plantcontrol.org/v2/controlsys/v2"

// thiranFixtures records frequency responses of Thiran filters.
func thiranFixtures() *file {
	f := &file{
		path: "../controlsys/thiran_fixtures_tests.blood", namespace: "controlsys", typ: "Thiran", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"tau: f64", "dt: f64", "omega: Vec<f64>", "response: Vec<f64>"},
	}
	omega := []float64{0, 0.3, 1, 2, 4}
	for _, v := range [][2]float64{{0.24, 0.1}, {0.03, 0.1}, {2.5, 0.5}, {3.7, 0.5}, {0, 0.1}} {
		s := must(controlsys.ThiranDelay(v[0], v[1]))
		var out []float64
		for _, z := range must(s.FreqResponse(omega)).Data {
			out = append(out, real(z), imag(z))
		}
		f.add(float(v[0]), float(v[1]), floats(omega), floats(out))
	}
	return f
}
