package main

import (
	"context"
	"math/rand/v2"

	"plantcontrol.org/v1/gonum/mat"
	"plantcontrol.org/v2/controlsys/v2"
)

// levels is an input that holds a random level for a few samples at a time.
func levels(rnd *rand.Rand, n int) []float64 {
	u := make([]float64, n)
	for k := range u {
		if k == 0 || rnd.IntN(6) == 0 {
			u[k] = rnd.NormFloat64()
		} else {
			u[k] = u[k-1]
		}
	}
	return u
}

func estimatedFixtures() *file {
	f := &file{
		path: "../controlsys/spectral_fixtures_tests.blood", namespace: "controlsys", typ: "Spectral", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"segment: u64", "overlap: u64", "u: Vec<f64>", "y: Vec<f64>", "omega: Vec<f64>", "h1: Vec<f64>", "h2: Vec<f64>", "ratio: Vec<f64>", "coherence: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(311, 312))
	for _, c := range [][3]int{{120, 30, 15}, {64, 16, 0}, {77, 22, 7}, {40, 13, 4}} {
		n, nfft, overlap := c[0], c[1], c[2]
		u, y := make([]float64, n), make([]float64, n)
		x := 0.0
		for k := range n {
			u[k] = rnd.NormFloat64()
			y[k] = x + 0.2*rnd.NormFloat64()
			x = 0.7*x + u[k]
		}
		out := map[controlsys.FreqRespEstMethod][]float64{}
		var omega, coherence []float64
		for _, method := range []controlsys.FreqRespEstMethod{controlsys.FreqRespEstH1, controlsys.FreqRespEstH2, controlsys.FreqRespEstFFT} {
			res := must(controlsys.FreqRespEst(mat.NewDense(1, n, u), mat.NewDense(1, n, y), 0.5, &controlsys.FreqRespEstOpts{NFFT: nfft, NOverlap: &overlap, Method: method}))
			for k := range res.Omega {
				h := res.H.At(k, 0, 0)
				out[method] = append(out[method], real(h), imag(h))
			}
			if method == controlsys.FreqRespEstH1 {
				omega = res.Omega
				coherence, _ = res.Coherence()
			}
		}
		f.add(whole(nfft), whole(overlap), floats(u), floats(y), floats(omega), floats(out["h1"]), floats(out["h2"]), floats(out["fft"]), floats(coherence))
	}
	return f
}

// processFixtures records noisy responses of process models and how near Go controlsys comes with 4 starts.
func processFixtures() *file {
	f := &file{
		path: "../controlsys/noisy_fixtures_tests.blood", namespace: "controlsys", typ: "Noisy", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"poles: u64", "pair: bool", "zero: bool", "integrator: bool", "delay: bool", "state: bool", "u: Vec<f64>", "y: Vec<f64>", "training: f64", "held_out: f64", "mean_alone: f64", "with_model: Vec<f64>"},
	}
	rnd := rand.New(rand.NewPCG(321, 322))
	const n, train, dt = 90, 65, 0.5
	for _, c := range []struct {
		s     controlsys.ProcessStructure
		p     controlsys.ProcessParameters
		state bool
	}{
		{controlsys.ProcessStructure{Poles: 1, Delay: true}, controlsys.ProcessParameters{Gain: 2, TimeConstants: []float64{3}, Delay: 1.3}, false},
		{controlsys.ProcessStructure{Poles: 2, Delay: true}, controlsys.ProcessParameters{Gain: -1.5, TimeConstants: []float64{1, 4}, Delay: 0.7}, true},
		{controlsys.ProcessStructure{Poles: 2, UnderdampedPair: true}, controlsys.ProcessParameters{Gain: 1, NaturalFrequency: 0.8, Damping: 0.3}, false},
		{controlsys.ProcessStructure{Poles: 1, Integrator: true}, controlsys.ProcessParameters{Gain: 0.4, TimeConstants: []float64{2}}, false},
		{controlsys.ProcessStructure{Poles: 2, Zero: true}, controlsys.ProcessParameters{Gain: 1.2, TimeConstants: []float64{1.5, 5}, ZeroTime: -2}, false},
	} {
		u := levels(rnd, n)
		sys := must(c.p.System(c.s))
		run := must(controlsys.Lsim(sys, mat.NewDense(n, 1, u), times(n, dt), nil))
		y := make([]float64, n)
		for k := range y {
			y[k] = run.Y.At(0, k) + 0.05*rnd.NormFloat64()
		}
		data := controlsys.ProcessFitData{Input: u, Output: y, SampleTime: dt, TrainingSamples: train}
		opts := controlsys.ProcessFitOptions{Structure: c.s, EstimateInitialState: c.state, EstimateOffset: c.state}
		res := must(controlsys.FitProcess(context.Background(), data, opts))
		same := must(controlsys.EvaluateProcess(context.Background(), data, opts, c.p))
		rho, _ := same.ResidualLagOne()
		f.add(whole(c.s.Poles), yes(c.s.UnderdampedPair), yes(c.s.Zero), yes(c.s.Integrator), yes(c.s.Delay), yes(c.state), floats(u), floats(y), float(res.TrainingNRMSE), float(res.ValidationNRMSE), float(same.ValidationMeanNRMSE),
			floats([]float64{same.TrainingNRMSE, same.ValidationNRMSE, rho}))
	}
	return f
}

// scannedFixtures records noisy responses of discrete models and Go controlsys' fits of orders 1 to 3.
func scannedFixtures() *file {
	f := &file{
		path: "../controlsys/scanned_fixtures_tests.blood", namespace: "controlsys", typ: "Scanned", source: "controlsys v2.5.2-0.20261217",
		fields: []string{"delay: u64", "feedthrough: bool", "at_rest: bool", "u: Vec<f64>", "y: Vec<f64>", "training: Vec<f64>", "held_out: Vec<f64>", "selected: u64"},
	}
	rnd := rand.New(rand.NewPCG(331, 332))
	const n, train = 130, 95
	for c := range 4 {
		u, y := levels(rnd, n), make([]float64, n)
		delay, through := c%3, c%2 == 1
		clean := make([]float64, n)
		at := func(x []float64, k int) float64 {
			if k < 0 {
				return 0
			}
			return x[k]
		}
		for k := range n {
			clean[k] = 1.2*at(clean, k-1) - 0.52*at(clean, k-2) + at(u, k-delay-1) - 0.4*at(u, k-delay-2)
			if through {
				clean[k] += 0.3 * at(u, k-delay)
			}
			y[k] = clean[k] + 0.03*rnd.NormFloat64()
		}
		opts := controlsys.IOStateSpaceOptions{MinOrder: 1, MaxOrder: 3, InputDelay: delay, DirectFeedthrough: through}
		if c >= 2 {
			opts.InitialCondition = controlsys.IOInitialZero
		}
		res := must(controlsys.IdentifyIOStateSpace(context.Background(), u[:train], y[:train], u[train:], y[train:], 0.5, opts))
		var training, held []float64
		for _, v := range res.Candidates {
			if v.Err != nil {
				panic(v.Err)
			}
			training = append(training, v.TrainingNRMSE)
			held = append(held, v.ValidationNRMSE)
		}
		f.add(whole(delay), yes(through), yes(c >= 2), floats(u), floats(y), floats(training), floats(held), whole(res.Selected))
	}
	return f
}

func times(n int, dt float64) []float64 {
	t := make([]float64, n)
	for k := range t {
		t[k] = float64(k) * dt
	}
	return t
}

func whole(n int) string { return ints([]int{n})[1 : len(ints([]int{n}))-1] }

func yes(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
