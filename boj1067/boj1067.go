//line boj1067/boj1067.gw:75
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const (
	mod   = 998244353 // $998244353 = 119\cdot2^{23}+1$, 소수
	proot = 3         // |mod|의 원시근
)

//line boj1067/boj1067.gw:100
func maxShift(x, y []int) int {
	N := len(x)

//line boj1067/boj1067.gw:197
	n := 1
	for n < 2*N {
		n <<= 1
	}
	c := make([]int, n)
	c[0] = x[0]
	for j := 1; j < N; j++ {
		c[j] = x[N-j]
	}
	fy := make([]int, n)
	copy(fy, y)
	ntt(c, false)
	ntt(fy, false)
	for i := range c {
		c[i] = c[i] * fy[i] % mod
	}
	ntt(c, true)

//line boj1067/boj1067.gw:103

//line boj1067/boj1067.gw:229
	best := 0
	for k := 0; k < N; k++ {
		if s := c[k] + c[k+N]; s > best {
			best = s
		}
	}

//line boj1067/boj1067.gw:104
	return best
}

//line boj1067/boj1067.gw:244
func power(b, e int) int {
	r := 1
	b %= mod
	for ; e > 0; e >>= 1 {
		if e&1 == 1 {
			r = r * b % mod
		}
		b = b * b % mod
	}
	return r
}

//line boj1067/boj1067.gw:260
func ntt(a []int, invert bool) {
	n := len(a)

//line boj1067/boj1067.gw:270
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}

//line boj1067/boj1067.gw:263

//line boj1067/boj1067.gw:285
	for length := 2; length <= n; length <<= 1 {
		w := power(proot, (mod-1)/length)
		if invert {
			w = power(w, mod-2)
		}
		for i := 0; i < n; i += length {
			wn := 1
			for j := 0; j < length/2; j++ {
				u := a[i+j]
				v := a[i+j+length/2] * wn % mod
				a[i+j] = (u + v) % mod
				a[i+j+length/2] = (u - v + mod) % mod
				wn = wn * w % mod
			}
		}
	}

//line boj1067/boj1067.gw:264

//line boj1067/boj1067.gw:305
	if invert {
		ninv := power(n, mod-2)
		for i := range a {
			a[i] = a[i] * ninv % mod
		}
	}

//line boj1067/boj1067.gw:265
}

//line boj1067/boj1067.gw:91
func main() {

//line boj1067/boj1067.gw:316
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	sc.Split(bufio.ScanWords)
	readInt := func() int {

//line boj1067/boj1067.gw:343
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "입력을 읽다가 탈이 났다: %v\n", err)
			} else {
				fmt.Fprintln(os.Stderr, "입력이 모자란다!")
			}
			os.Exit(1)
		}
		v, err := strconv.Atoi(sc.Text())
		if err != nil {
			fmt.Fprintf(os.Stderr, "수가 아닌 낱말이 끼어 있다: %q\n", sc.Text())
			os.Exit(1)
		}

//line boj1067/boj1067.gw:321
		return v
	}

	N := readInt()
	if N < 1 {
		fmt.Fprintln(os.Stderr, "수열의 길이는 1 이상이어야 한다!")
		os.Exit(1)
	}
	x := make([]int, N)
	for i := range x {
		x[i] = readInt()
	}
	y := make([]int, N)
	for i := range y {
		y[i] = readInt()
	}

//line boj1067/boj1067.gw:93
	fmt.Println(maxShift(x, y))
}
