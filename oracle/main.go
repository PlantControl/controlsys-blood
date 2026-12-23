// Command oracle writes the Blood test fixtures whose expected values come from gonum and Go controlsys.
package main

import "log"

func main() {
	for _, f := range []*file{luFixtures(), conditionFixtures(), choleskyFixtures(), qrFixtures(), spectrumFixtures(), sylvesterFixtures(), symmetricFixtures(), svdFixtures(), rankFixtures(), pencilFixtures(), separationFixtures(), delayFixtures(), responseFixtures(), simulateFixtures(), reduceFixtures(), zerosFixtures(), normsFixtures(), marginsFixtures(), stepInfoFixtures(), thiranFixtures(), convertFixtures(), placeFixtures(), riccatiFixtures(), implicitFixtures(), rationalFixtures(), measuredFixtures(), sampledFixtures(), loopedFixtures(), fittedFixtures(), locusFixtures(), modalFixtures(), passivityFixtures(), estimateFixtures(), synthesisFixtures(), weightFixtures(), pidFixtures(), aimedFixtures(), estimatedFixtures(), processFixtures(), scannedFixtures(), controlFixtures()} {
		if err := f.write(); err != nil {
			log.Fatal(err)
		}
	}
}
