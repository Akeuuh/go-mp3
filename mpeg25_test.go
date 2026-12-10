// Copyright 2026 The go-mp3 Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mp3

import (
	"encoding/binary"
	"fmt"
	"io/ioutil"
	"math"
	"os"
	"testing"
)

// power returns the energy of the left channel at freq Hz.
func power(pcm []byte, rate int, freq float64) float64 {
	var re, im float64
	for i := 0; i+4 <= len(pcm); i += 4 {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i:])))
		t := 2 * math.Pi * freq * float64(i/4) / float64(rate)
		re += v * math.Cos(t)
		im += v * math.Sin(t)
	}
	return re*re + im*im
}

func TestMPEG25(t *testing.T) {
	for _, rate := range []int{8000, 11025, 12000} {
		t.Run(fmt.Sprint(rate), func(t *testing.T) {
			f, err := os.Open(fmt.Sprintf("testdata/sine440_%d.mp3", rate))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			d, err := NewDecoder(f)
			if err != nil {
				t.Fatal(err)
			}
			if d.SampleRate() != rate {
				t.Fatalf("SampleRate() = %d, want %d", d.SampleRate(), rate)
			}
			pcm, err := ioutil.ReadAll(d)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(pcm) / 4; n < rate || n > rate*3/2 {
				t.Fatalf("decoded %d samples, want about %d", n, rate)
			}
			// The fixture is a 1 s 440 Hz sine: that tone must dominate a nearby one.
			if p440, p1000 := power(pcm, rate, 440), power(pcm, rate, 1000); p440 < 100*p1000 {
				t.Errorf("440 Hz power %g not dominant over 1000 Hz power %g", p440, p1000)
			}
		})
	}
}
