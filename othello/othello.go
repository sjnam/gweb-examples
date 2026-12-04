//line othello/othello.gw:101
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

//line othello/othello.gw:126
const (
	m = 8 // 행의 수
	n = 8 // 열의 수
	p = 2 // 경기자의 수
)

//line othello/othello.gw:136
var (
	board  [m + 2][n + 2]int // 지금 판의 칸들
	move   int               // 지금 몇 번째 수인가
	deli   = [8]int{-1, -1, -1, 0, 0, 1, 1, 1}
	delj   = [8]int{-1, 0, 1, -1, 1, -1, 0, 1}
	buffer [8]byte // 입력을 받는 곳
	total  [p]int  // 색마다 판에 보이는 돌의 수
	in     = bufio.NewReader(os.Stdin)
	out    = bufio.NewWriter(os.Stdout)

//line othello/othello.gw:145
)

//line othello/othello.gw:253
func islegal(i, j, c int) bool {
	if board[i][j] >= 0 {
		return false // 이미 찼다
	}
	if move <= 0 {
		return true // 이제 막 시작했다
	}
	for k := 0; k < 8; k++ {

//line othello/othello.gw:272
		for ii, jj, l := i+deli[k], j+delj[k], 0; board[ii][jj] >= 0; ii, jj, l = ii+deli[k], jj+delj[k], l+1 {
			if board[ii][jj] == c {
				if l > 0 {
					return true // 적어도 |l|칸을 뒤집는다
				}
				break
			}
		}

//line othello/othello.gw:262
	}
	return false
}

//line othello/othello.gw:317
func printBoard() {
	for k := 0; k < p; k++ {
		total[k] = 0
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if k := board[i][j]; k >= 0 {
				total[k]++
				out.WriteByte('0' + byte(k))
			} else {
				out.WriteByte('.')
			}
		}
		if i == m {
			for k := 0; k < p; k++ {
				fmt.Fprintf(out, " %d", total[k])
			}
		}
		out.WriteByte('\n')
	}
}

//line othello/othello.gw:114
func main() {
	var i, j, k, ii, jj, pass, player int

//line othello/othello.gw:150
	for i = 0; i <= m+1; i++ {
		for j = 0; j <= n+1; j++ {
			board[i][j] = -1
		}
	}

//line othello/othello.gw:117

//line othello/othello.gw:167
	for move, player = 1-p*p, 0; ; move, player = move+1, (player+1)%p {
		for pass = 0; pass < p; pass++ {

//line othello/othello.gw:185
			for i = 1; i <= m; i++ {
				for j = 1; j <= n; j++ {
					if islegal(i, j, player) {
						goto nextmove
					}
				}
			}

//line othello/othello.gw:170
			fmt.Fprintf(out, "(player %c cannot move)\n", '0'+player)
			player = (player + 1) % p
		}
		break // 게임이 끝났다: $p$명이 잇달아 넘겼다
	nextmove:
		fmt.Fprintf(out, "Move %d, player %c: ", move, '0'+player)
		out.Flush() // 사용자가 물음을 꼭 보게 한다

//line othello/othello.gw:222
		k = 0
		for k < len(buffer)-1 {
			c, err := in.ReadByte()
			if err == io.EOF {
				break
			} else if err != nil {
				out.Flush()
				fmt.Fprintf(os.Stderr, "Trouble reading the input: %v\n", err)
				os.Exit(-2)
			}
			buffer[k] = c
			k++
			if c == '\n' {
				break
			}
		}
		if k == 0 {
			out.Flush()
			fmt.Fprintf(os.Stderr, "Unexpected end of input!\n")
			os.Exit(-1)
		}
		buffer[k] = 0

//line othello/othello.gw:203
		j, i = int(buffer[0])-'a'+1, int(buffer[1])-'0'
		if i < 1 || i > m || j < 1 || j > n {
			fmt.Fprintf(os.Stderr, "Cell `%c%c' doesn't exist!\n", buffer[0], buffer[1])
			printBoard()
			goto nextmove
		}
		if !islegal(i, j, player) {
			fmt.Fprintf(os.Stderr, "No! `%c%c' isn't a legal move for %c.\n",
				buffer[0], buffer[1], '0'+player)
			printBoard()
			goto nextmove
		}

//line othello/othello.gw:178

//line othello/othello.gw:287
		board[i][j] = player
		if move > 0 {
			for k = 0; k < 8; k++ {

//line othello/othello.gw:299
				for ii, jj = i+deli[k], j+delj[k]; board[ii][jj] >= 0; ii, jj = ii+deli[k], jj+delj[k] {
					if board[ii][jj] == player {

//line othello/othello.gw:307
						for ii, jj = ii-deli[k], jj-delj[k]; ii != i || jj != j; ii, jj = ii-deli[k], jj-delj[k] {
							board[ii][jj] = player
						}

//line othello/othello.gw:302
						break
					}
				}

//line othello/othello.gw:291
			}
		}

//line othello/othello.gw:179
		if buffer[2] == '!' {
			printBoard()
		}
	}

//line othello/othello.gw:118
	printBoard()
	out.Flush()
}
