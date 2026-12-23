// Command oracle writes the Blood test fixtures whose expected values come from gonum.
package main

import "log"

func main() {
	for _, f := range []*file{luFixtures(), conditionFixtures(), choleskyFixtures(), qrFixtures(), spectrumFixtures(), sylvesterFixtures()} {
		if err := f.write(); err != nil {
			log.Fatal(err)
		}
	}
}
