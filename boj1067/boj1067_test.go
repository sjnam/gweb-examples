//line boj1067/boj1067.gw:363
package main

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

//line boj1067/boj1067.gw:376
var samples = []struct {
	in   string
	want int
}{
	{"4\n1 2 3 4\n6 7 8 5\n", 70},
	{"5\n1 1 1 1 1\n1 1 1 1 1\n", 5},
	{"10\n23 4 95 20 17 94 63 44 13 96\n87 54 13 18 61 24 17 94 53 2\n", 28886},
}

//line boj1067/boj1067.gw:387
func TestSamples(t *testing.T) {
	for i, s := range samples {

//line boj1067/boj1067.gw:399
		var v []int
		for _, f := range strings.Fields(s.in) {
			n, err := strconv.Atoi(f)
			if err != nil {
				t.Fatalf("입력 예 %d: 수가 아닌 낱말 %q", i+1, f)
			}
			v = append(v, n)
		}
		N := v[0]
		if len(v) != 1+2*N {
			t.Fatalf("입력 예 %d: 수가 %d개여야 하는데 %d개다", i+1, 1+2*N, len(v))
		}
		x, y := v[1:1+N], v[1+N:]

//line boj1067/boj1067.gw:390
		if got := maxShift(x, y); got != s.want {
			t.Errorf("입력 예 %d: 답이 %d로 나왔는데, %d여야 한다", i+1, got, s.want)
		}
	}
}

//line boj1067/boj1067.gw:418
func TestBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1067, 1))
	for N := 1; N <= 70; N++ {
		x := make([]int, N)
		y := make([]int, N)
		for i := range N {
			x[i], y[i] = r.IntN(100), r.IntN(100)
		}

//line boj1067/boj1067.gw:435
		want := 0
		for k := range N {
			s := 0
			for i := range N {
				s += x[i] * y[(i+k)%N]
			}
			want = max(want, s)
		}

//line boj1067/boj1067.gw:427
		if got := maxShift(x, y); got != want {
			t.Errorf("x=%v, y=%v: 답이 %d로 나왔는데, %d여야 한다", x, y, got, want)
		}
	}
}

//line boj1067/boj1067.gw:448
func TestLargest(t *testing.T) {
	const N = 60000
	x := make([]int, N)
	y := make([]int, N)
	for i := range N {
		x[i], y[i] = 99, 99
	}
	if got, want := maxShift(x, y), 99*99*N; got != want {
		t.Errorf("답이 %d로 나왔는데, %d여야 한다", got, want)
	}
}
