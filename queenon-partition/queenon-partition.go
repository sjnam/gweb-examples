//line queenon-partition/queenon-partition.gw:167
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

//line queenon-partition/queenon-partition.gw:208
const (
	maxN = 16
	maxn = 512

//line queenon-partition/queenon-partition.gw:211
)

//line queenon-partition/queenon-partition.gw:371
const mpUnits = `numeric h,u; u=1cm; n*h=N*u;
primarydef x!y = (x*u,y*u) enddef;

`

//line queenon-partition/queenon-partition.gw:381
const mpColors = `string ch;
picture pic[];
pic[ASCII "W"]=nullpicture;
currentpicture:=nullpicture;
fill (0,0)--(h,0)--(h,h)--(0,h)--cycle withcolor red;
pic[ASCII "R"]=currentpicture;
fill (0,0)--(h,0)--(h,h)--(0,h)--cycle withcolor blue;
pic[ASCII "B"]=currentpicture;
fill (0,0)--(h,0)--(h,h)--(0,h)--cycle withcolor green;
pic[ASCII "G"]=currentpicture;
currentpicture:=nullpicture;

`

//line queenon-partition/queenon-partition.gw:399
const mpRowDef = `newinternal ny;
def row expr s =
  ny:=ny+1;
  for j=0 upto length s-1:
    ch:=substring(j,j+1) of s;
    draw pic[ASCII ch] shifted (j*h,ny*h);
  endfor
enddef;

beginfig(0)
ny:=-1;
`

//line queenon-partition/queenon-partition.gw:430
const mpTail = `for i=0 upto n: draw (0,i*h)--(n*h,i*h); draw (i*h,0)--(i*h,n*h); endfor
for i=0 upto N-1:
  draw 0!i--(N-i)!N;
  draw i!0--N!(N-i);
  draw 0!(N-i)--(N-i)!0;
  draw i!N--N!i;
endfor
endfig;
bye.
`

//line queenon-partition/queenon-partition.gw:193
var out = bufio.NewWriter(os.Stdout)

//line queenon-partition/queenon-partition.gw:214
var (
	N, n    int // 명령줄 인자
	nn, Nnn int // $n+n$과 $N\cdot nn$
)

//line queenon-partition/queenon-partition.gw:251
var ass [maxn][maxn]int

//line queenon-partition/queenon-partition.gw:323
var IJcount [2 * maxN][2 * maxN]int

//line queenon-partition/queenon-partition.gw:198
func die(code int, format string, a ...any) {
	out.Flush()
	fmt.Fprintf(os.Stderr, format, a...)
	os.Exit(code)
}

//line queenon-partition/queenon-partition.gw:258
func IJset(x, xd, y, yd, i, j int) {
	I := (x + x + xd + y + y + yd + nn) / nn
	J := (Nnn + y + y + yd - x - x - xd + nn) / nn
	acc := I<<16 - J
	if acc < ass[i][j] {
		ass[i][j] = acc
	}
}

//line queenon-partition/queenon-partition.gw:289
func Ipart(a int) int { return a>>16 + 1 }

func Jpart(a int) int { return -a & 0xffff }

//line queenon-partition/queenon-partition.gw:296
func encode(t int) byte {
	switch {
	case t < 10:
		return byte('0' + t)
	case t < 36:
		return byte('a' + t - 10)
	case t < 62:
		return byte('A' + t - 36)
	}
	return '?'
}

//line queenon-partition/queenon-partition.gw:180
func main() {

//line queenon-partition/queenon-partition.gw:223
	bad := len(os.Args) != 3
	if !bad {
		var e1, e2 error
		N, e1 = strconv.Atoi(os.Args[1])
		n, e2 = strconv.Atoi(os.Args[2])
		bad = e1 != nil || e2 != nil
	}
	if bad {
		die(1, "쓰는 법: %s N n\n", os.Args[0])
	}
	if N < 1 || N > maxN {
		die(2, "다시 컴파일하라. 지금은 N이 1과 %d 사이여야 한다!\n", maxN)
	}
	if n < 1 || n > maxn {
		die(2, "다시 컴파일하라. 지금은 n이 1과 %d 사이여야 한다!\n", maxn)
	}
	if n < N*N {
		fmt.Fprintln(os.Stderr, "조심하라: n이 N^2보다 작다!")
	}
	nn = n + n
	Nnn = N * nn

//line queenon-partition/queenon-partition.gw:182

//line queenon-partition/queenon-partition.gw:270
	for i := range n {
		for j := range n {
			ass[i][j] = N << 17 // $\infty$
		}
	}
	for x := range n * N {
		for y := range n * N {
			i, j := x/N, y/N        // $nN\times nN$ 격자의 화소를 하나씩 본다
			IJset(x, 0, y, 1, i, j) // $(x,y+\half)$의 칸
			IJset(x, 2, y, 1, i, j) // $(x+1,y+\half)$의 칸
			IJset(x, 1, y, 0, i, j) // $(x+\half,y)$의 칸
			IJset(x, 1, y, 2, i, j) // $(x+\half,y+1)$의 칸
		}
	}

//line queenon-partition/queenon-partition.gw:183

//line queenon-partition/queenon-partition.gw:312
	for j := n - 1; j >= 0; j-- {
		for i := range n {
			fmt.Fprintf(out, " %c%c",
				encode(Ipart(ass[i][j])), encode(Jpart(ass[i][j])))
		}
		fmt.Fprintln(out)
	}

//line queenon-partition/queenon-partition.gw:184

//line queenon-partition/queenon-partition.gw:326
	for i := range n {
		for j := range n {
			k := ass[i][j]
			IJcount[Ipart(k)-1][Jpart(k)-1]++
		}
	}
	for j := N + N - 1; j >= 0; j-- {
		for i := 0; i < N+N; i++ {
			fmt.Fprintf(out, "%4d", IJcount[i][j])
		}
		fmt.Fprintln(out)
	}

//line queenon-partition/queenon-partition.gw:185

//line queenon-partition/queenon-partition.gw:344
	name := fmt.Sprintf("/tmp/queenon-partition-%d-%d.mp", N, n)
	f, err := os.Create(name)
	if err != nil {
		die(5, "쓰려고 열 수 없는 파일이 있다: `%s'!\n", name)
	}
	mp := bufio.NewWriter(f)
	fmt.Fprintf(mp, "%% produced by %s %d %d\n", os.Args[0], N, n)
	fmt.Fprintf(mp, "N=%d; n=%d;\n", N, n)
	mp.WriteString(mpUnits)
	mp.WriteString(mpColors)
	mp.WriteString(mpRowDef)

//line queenon-partition/queenon-partition.gw:417
	for j := n - 1; j >= 0; j-- {
		mp.WriteString("row \"")
		for i := range n {
			k := ass[i][j]
			mp.WriteByte("WRGB"[2*(Ipart(k)&1)+(Jpart(k)&1)])
		}
		mp.WriteString("\"\n")
	}

//line queenon-partition/queenon-partition.gw:356
	mp.WriteString(mpTail)
	if mp.Flush() != nil || f.Close() != nil {
		die(5, "쓰다가 탈이 난 파일이 있다: `%s'!\n", name)
	}
	fmt.Fprintf(os.Stderr, "좋다, %s 파일 `%s'를 썼다.\n", "METAPOST", name)

//line queenon-partition/queenon-partition.gw:186
	out.Flush()
}
