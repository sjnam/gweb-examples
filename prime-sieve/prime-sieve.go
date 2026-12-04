//line prime-sieve/prime-sieve.gw:69
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"os"
)

//line prime-sieve/prime-sieve.gw:97
const (
	del  = 100000000  // 구간 크기 $\delta$, $128$의 배수
	kmax = 10000      // $p_{kmax}^2>s_t$인 첨자
	ones = ^uint64(0) // 모두 1인 낱말, 원본의 |-1|
)

//line prime-sieve/prime-sieve.gw:104
var (
	infile    *os.File
	outfile   *bufio.Writer
	prime     [kmax]uint32 // $|prime|[k]=p_{k+1}$
	start     [kmax]int    // 구간을 초기화할 때 쓰는 첨자
	sieve     [2 + del/128]uint64
	s0        uint64                       // 첫 구간의 시작
	tt        int                          // 구간의 수
	st        uint64                       // 마지막 구간의 끝
	lastprime uint64                       // 지금까지 본 가장 큰 소수(있다면)
	bestgap   = 256                        // 간격을 알릴 하한
	sv        [11]uint64                   // 가장 작은 소수들의 비트 무늬
	rem       [11]int                      // 가장 작은 소수들의 자리 옮김 양
	out       = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼
)

//line prime-sieve/prime-sieve.gw:83
func main() {
	var j, k, d, ii, kk int
	var x, y, z, s, ss uint64

//line prime-sieve/prime-sieve.gw:127
	{
		ok := len(os.Args) == 5
		if ok {
			var t32 int32
			_, err1 := fmt.Sscanf(os.Args[1], "%d", &s0)
			_, err2 := fmt.Sscanf(os.Args[2], "%d", &t32)
			tt = int(t32)
			ok = err1 == nil && err2 == nil && tt >= 0
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "Usage: %s s[0] t inputfile outputfile\n", os.Args[0])
			os.Exit(-1)
		}
	}

//line prime-sieve/prime-sieve.gw:148
	{
		var err error
		if infile, err = os.Open(os.Args[3]); err != nil {
			fmt.Fprintf(os.Stderr, "I can't open %s for binary input!\n", os.Args[3])
			os.Exit(-2)
		}
		f, err := os.Create(os.Args[4])
		if err != nil {
			fmt.Fprintf(os.Stderr, "I can't open %s for text output!\n", os.Args[4])
			os.Exit(-3)
		}
		outfile = bufio.NewWriter(f)
	}

//line prime-sieve/prime-sieve.gw:142
	st = s0 + uint64(tt)*del

//line prime-sieve/prime-sieve.gw:168
	if del%128 != 0 {
		fmt.Fprintf(os.Stderr, "Oops: The sieve size %d isn't a multiple of 128!\n", del)
		os.Exit(-4)
	}
	if s0&1 != 0 {
		fmt.Fprintf(os.Stderr, "The starting point %d isn't even!\n", s0)
		os.Exit(-5)
	}
	if s0 < 1<<32 && s0*s0 < del {
		fmt.Fprintf(os.Stderr, "The starting point %d is less than sqrt(%d)!\n", s0, del)
		os.Exit(-6)
	}

//line prime-sieve/prime-sieve.gw:185
	for k = 0; ; k++ {
		if k >= kmax {
			fmt.Fprintf(os.Stderr, "Oops: Please recompile me with kmax>%d!\n", kmax)
			os.Exit(-7)
		}
		var buf [4]byte
		if _, err := io.ReadFull(infile, buf[:]); err != nil {
			var p uint32
			if k > 0 {
				p = prime[k-1]
			}
			fmt.Fprintf(os.Stderr, "The input file ended prematurely (%d^2<%d)!\n", p, st)
			os.Exit(-8)
		}
		prime[k] = binary.NativeEndian.Uint32(buf[:])
		if k == 0 && prime[0] != 2 {
			fmt.Fprintf(os.Stderr, "The input file begins with %d, not 2!\n", prime[0])
			os.Exit(-9)
		} else if k > 0 && prime[k] <= prime[k-1] {
			fmt.Fprintf(os.Stderr, "The input file has consecutive entries %d,%d!\n",
				prime[k-1], prime[k])
			os.Exit(-10)
		}
		if uint64(prime[k])*uint64(prime[k]) > st {
			break
		}
	}
	fmt.Fprintf(out, "%d primes successfully loaded from %s\n", k, os.Args[3])

//line prime-sieve/prime-sieve.gw:145
	fmt.Fprintf(out, "Sieving between s[0]=%d and s[t]=%d:\n", s0, st)

//line prime-sieve/prime-sieve.gw:87

//line prime-sieve/prime-sieve.gw:229
	for k = 1; uint64(prime[k])*uint64(prime[k]) < s0; k++ {
		j = int(s0 % uint64(prime[k]))
		if j&1 != 0 {
			start[k] = int(prime[k]) - ((j + 1) >> 1)
		} else {
			start[k] = (int(prime[k]) - j - 1) >> 1
		}
	}
	kk = k

//line prime-sieve/prime-sieve.gw:245
	for k = 1; prime[k] < 32 && k < kk; k++ {
		for x, y = 0, 1<<start[k]; x != y; x, y = y, y|y<<prime[k] {
		}
		sv[k], rem[k] = x, 64%int(prime[k])
	}
	d = k // |d|는 아주 작지 않은 가장 작은 소수의 첨자

//line prime-sieve/prime-sieve.gw:254
	ss = s0                 // 다음 구간의 바탕 주소
	sieve[1+del/128] = ones // 파수꾼을 둔다

//line prime-sieve/prime-sieve.gw:88
	for ii = 0; ii < tt; ii++ {

//line prime-sieve/prime-sieve.gw:258
		s, ss = ss, ss+del // $s=s_i$, $|ss|=s_{i+1}$
		fmt.Fprintf(out, "Beginning segment %d\n", s)

//line prime-sieve/prime-sieve.gw:266
		for j = 0; j < del/128; j++ {
			z = 0
			for k = 1; k < d; k++ {
				z |= sv[k]
				sv[k] = sv[k]<<(int(prime[k])-rem[k]) | sv[k]>>rem[k]
			}
			sieve[j] = z
		}

//line prime-sieve/prime-sieve.gw:283
		for k = d; k < kk; k++ {
			for j = start[k]; j < del/2; j += int(prime[k]) {
				sieve[j>>6] |= 1 << (j & 0x3f)
			}
			start[k] = j - del/2
		}

//line prime-sieve/prime-sieve.gw:294
		for uint64(prime[k])*uint64(prime[k]) < ss {
			for j = int((uint64(prime[k])*uint64(prime[k]) - s - 1) >> 1); j < del/2; j += int(prime[k]) {
				sieve[j>>6] |= 1 << (j & 0x3f)
			}
			start[k] = j - del/2
			k++
		}
		kk = k

//line prime-sieve/prime-sieve.gw:345
		j = 0

//line prime-sieve/prime-sieve.gw:373
		if lastprime <= s-128 || sieve[j] == ones {
			for ; sieve[j] == ones; j++ {
			}
			if j == del/128 {
				goto donewithseg
			}
			x = s + uint64(j<<7) + 2*uint64(bits.TrailingZeros64(^sieve[j])) + 1 // 이 구간의 첫 소수
			if lastprime != 0 {

//line prime-sieve/prime-sieve.gw:412
				if x-lastprime >= uint64(bestgap) {
					bestgap = int(x - lastprime)
					fmt.Fprintf(outfile, "%d is followed by a gap of length %d\n", lastprime, bestgap)
				}

//line prime-sieve/prime-sieve.gw:382
			} else {
				k = int(x - s0)
				fmt.Fprintf(outfile, "The first prime is %d = s[0]+%d\n", x, k)
			}
		}

//line prime-sieve/prime-sieve.gw:347
		for { // 여기서 |j<del/128|이고 |sieve[j]!=-1|이다
			for j++; sieve[j] != ones; j++ {
			}
			if j < del/128 {
				k = j - 1
				for j++; sieve[j] == ones; j++ {
				}
				if j == del/128 {
					break
				}

//line prime-sieve/prime-sieve.gw:395
				if (j-k)<<7+126 >= bestgap {
					x = s + uint64(j<<7) + 2*uint64(bits.TrailingZeros64(^sieve[j])) + 1 // 간격 뒤의 첫 소수

//line prime-sieve/prime-sieve.gw:409
					lastprime = s + uint64(k<<7) + 2*uint64(bits.Len64(^sieve[k])-1) + 1

//line prime-sieve/prime-sieve.gw:398

//line prime-sieve/prime-sieve.gw:412
					if x-lastprime >= uint64(bestgap) {
						bestgap = int(x - lastprime)
						fmt.Fprintf(outfile, "%d is followed by a gap of length %d\n", lastprime, bestgap)
					}

//line prime-sieve/prime-sieve.gw:399
				}

//line prime-sieve/prime-sieve.gw:358
			} else { // |j=1+del/128|이고 |sieve[del/128-1]!=-1|이다
				k = del/128 - 1
				break
			}
		}

//line prime-sieve/prime-sieve.gw:409
		lastprime = s + uint64(k<<7) + 2*uint64(bits.Len64(^sieve[k])-1) + 1

//line prime-sieve/prime-sieve.gw:364
	donewithseg:

//line prime-sieve/prime-sieve.gw:90
	}

//line prime-sieve/prime-sieve.gw:418
	if lastprime != 0 {
		k = int(st - lastprime)
		fmt.Fprintf(outfile, "The final prime is %d = s[t]-%d.\n", lastprime, k)
	} else {
		fmt.Fprintf(outfile, "No prime numbers exist between s[0] and s[t].\n")
	}

//line prime-sieve/prime-sieve.gw:92
	outfile.Flush()
	out.Flush()
}
