//line ntt/ntt.gw:45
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

//line ntt/ntt.gw:366
func power(base, exp int) int {
	base %= mod
	result := 1
	for exp > 0 {
		if exp&1 == 1 {
			result = result * base % mod
		}
		base = base * base % mod
		exp >>= 1
	}
	return result
}

//line ntt/ntt.gw:385
func ntt(a []int, invert bool) {
	n := len(a)

//line ntt/ntt.gw:395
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

//line ntt/ntt.gw:388

//line ntt/ntt.gw:411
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

//line ntt/ntt.gw:389

//line ntt/ntt.gw:431
	if invert {
		ninv := power(n, mod-2)
		for i := range a {
			a[i] = a[i] * ninv % mod
		}
	}

//line ntt/ntt.gw:390
}

//line ntt/ntt.gw:444
func convolution(a, b []int) []int {
	size := len(a) + len(b) - 1
	n := 1
	for n < size {
		n <<= 1
	}
	fa := make([]int, n)
	fb := make([]int, n)
	copy(fa, a)
	copy(fb, b)
	ntt(fa, false)
	ntt(fb, false)
	for i := range fa {
		fa[i] = fa[i] * fb[i] % mod
	}
	ntt(fa, true)
	return fa[:size]
}

//line ntt/ntt.gw:63
func main() {

//line ntt/ntt.gw:468
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	sc.Split(bufio.ScanWords)
	readInt := func() int {

//line ntt/ntt.gw:504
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

//line ntt/ntt.gw:473
		return v
	}

	n := readInt()
	m := readInt()
	a := make([]int, n)
	for i := range a {
		a[i] = readInt()
	}
	b := make([]int, m)
	for i := range b {
		b[i] = readInt()
	}

	c := convolution(a, b)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for i, v := range c {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(strconv.Itoa(v))
	}
	out.WriteByte('\n')

//line ntt/ntt.gw:65
}
