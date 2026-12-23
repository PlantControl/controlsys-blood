// Command example checks the output of the Blood example, read from standard input, against Go
// controlsys to a relative 1e-9.
package main

import (
	"bufio"
	"fmt"
	"log"
	"math/cmplx"
	"os"
	"strconv"
	"strings"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func scaledIdentity(n int, by float64) *mat.Dense {
	m := mat.NewDense(n, n, nil)
	for i := range n {
		m.Set(i, i, by)
	}
	return m
}

func values(m *mat.Dense) []complex128 {
	var out []complex128
	r, c := m.Dims()
	for i := range r {
		for j := range c {
			out = append(out, complex(m.At(i, j), 0))
		}
	}
	return out
}

func main() {
	plant := must(controlsys.NewFromSlices(4, 1, 4,
		[]float64{0, 1, 0, 0, 0, -0.1, 3, 0, 0, 0, 0, 1, 0, -0.5, 30, 0}, []float64{0, 2, 0, 5},
		scaledIdentity(4, 1).RawMatrix().Data, make([]float64, 4), 0))
	design := must(controlsys.Lqr(plant.A, plant.B, scaledIdentity(4, 10), scaledIdentity(1, 1), nil))
	closed := must(controlsys.Feedback(plant, must(controlsys.NewGain(design.K, 0)), -1))
	sampled := must(closed.C2D(0.02, controlsys.C2DOptions{Method: controlsys.C2DMethodZOH}))
	want := map[string][]complex128{
		"plant poles":             must(plant.Poles()),
		"gain":                    values(design.K),
		"closed-loop poles":       must(closed.Poles()),
		"closed-loop DC gain":     values(must(closed.DCGain())),
		"controllability Gramian": values(must(controlsys.Gram(closed, controlsys.GramControllability))),
		"sampled poles":           must(sampled.Poles()),
	}
	worst := 0.0
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		name, rest, _ := strings.Cut(in.Text(), ":")
		expected, ok := want[name]
		if !ok {
			continue
		}
		delete(want, name)
		var got []complex128
		fields := strings.Fields(rest)
		poles := strings.HasSuffix(name, "poles")
		for i := 0; i < len(fields); i++ {
			v := complex(must(strconv.ParseFloat(fields[i], 64)), 0)
			if poles {
				i++
				v += complex(0, must(strconv.ParseFloat(fields[i], 64)))
			}
			got = append(got, v)
		}
		if len(got) != len(expected) {
			log.Fatalf("%s: %d values, want %d", name, len(got), len(expected))
		}
		size := 0.0
		for _, v := range expected {
			size = max(size, cmplx.Abs(v))
		}
		for i, v := range got {
			off := cmplx.Abs(v - expected[i])
			if poles {
				for _, e := range expected {
					off = min(off, cmplx.Abs(v-e))
				}
			}
			worst = max(worst, off/size)
		}
	}
	if len(want) > 0 {
		log.Fatalf("missing from the output: %v", want)
	}
	if worst > 1e-9 {
		log.Fatalf("worst relative difference %.2g", worst)
	}
	fmt.Printf("agrees with Go controlsys: worst relative difference %.2g\n", worst)
}
