//line perec/perec.gw:120
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/sjnam/go-sgb/gbbasic"
)

//line perec/perec.gw:146
type cell struct{ x, y int }

var tour = []cell{
	{6, 6}, {8, 7}, {10, 6}, {8, 5}, {10, 4}, {9, 2}, {7, 1}, {8, 3}, {6, 2}, {4, 1},
	{2, 2}, {1, 4}, {3, 5}, {4, 3}, {3, 1}, {5, 2}, {6, 4}, {4, 5}, {5, 7}, {3, 8},
	{4, 10}, {6, 9}, {4, 8}, {2, 9}, {1, 7}, {3, 6}, {5, 5}, {7, 4}, {8, 6}, {10, 5},
	{9, 7}, {10, 9}, {8, 10}, {7, 8}, {5, 9}, {6, 7}, {8, 8}, {7, 10}, {9, 9}, {10, 7},
	{9, 5}, {7, 6}, {8, 4}, {10, 3}, {9, 1}, {7, 2}, {5, 3}, {6, 1}, {7, 3}, {9, 4},
	{10, 2}, {8, 1}, {9, 3}, {10, 1}, {8, 2}, {6, 3}, {5, 1}, {3, 2}, {1, 1}, {2, 3},
	{1, 5}, {2, 7}, {1, 9}, {3, 10}, {2, 8}, {3, 9}, {5, 10}, {6, 8}, {4, 7}, {2, 6},
	{1, 8}, {2, 10}, {4, 9}, {6, 10}, {8, 9}, {10, 10}, {9, 8}, {7, 7}, {6, 5}, {4, 6},
	{3, 4}, {4, 2}, {2, 1}, {1, 3}, {2, 5}, {4, 4}, {5, 6}, {3, 7}, {5, 8}, {7, 9},
	{9, 10}, {10, 8}, {9, 6}, {7, 5}, {5, 4}, {3, 3}, {1, 2}, {2, 4}, {1, 6},
}

//line perec/perec.gw:187
func name(c cell) string { return fmt.Sprintf("%d.%d", c.y-1, c.x-1) }

//line perec/perec.gw:266
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

//line perec/perec.gw:524
var square = [10][10][2]int{
	{{4, 0}, {2, 1}, {5, 2}, {1, 3}, {3, 4}, {6, 5}, {9, 6}, {0, 7}, {7, 8}, {8, 9}},
	{{3, 3}, {7, 9}, {8, 8}, {0, 4}, {6, 6}, {9, 1}, {2, 5}, {1, 2}, {4, 7}, {5, 0}},
	{{0, 1}, {9, 5}, {6, 3}, {7, 0}, {4, 8}, {1, 9}, {3, 2}, {5, 4}, {8, 6}, {2, 7}},
	{{7, 6}, {3, 7}, {9, 4}, {8, 2}, {0, 9}, {2, 8}, {1, 1}, {6, 0}, {5, 3}, {4, 5}},
	{{2, 4}, {1, 8}, {7, 1}, {6, 7}, {8, 5}, {3, 0}, {5, 9}, {4, 6}, {0, 2}, {9, 3}},
	{{5, 8}, {8, 0}, {0, 5}, {3, 9}, {9, 7}, {7, 2}, {4, 4}, {2, 3}, {6, 1}, {1, 6}},
	{{8, 7}, {4, 2}, {2, 0}, {5, 5}, {7, 3}, {0, 6}, {6, 8}, {9, 9}, {1, 4}, {3, 1}},
	{{1, 5}, {0, 3}, {4, 9}, {2, 6}, {5, 1}, {8, 4}, {7, 7}, {3, 8}, {9, 0}, {6, 2}},
	{{9, 2}, {6, 4}, {3, 6}, {4, 1}, {1, 0}, {5, 7}, {8, 3}, {7, 5}, {2, 9}, {0, 8}},
	{{6, 9}, {5, 6}, {1, 7}, {9, 8}, {2, 2}, {4, 3}, {0, 0}, {8, 1}, {3, 5}, {7, 4}},
}

//line perec/perec.gw:133
func main() {

//line perec/perec.gw:166
	g, err := gbbasic.Board(10, 10, 0, 0, 5, 0, false)
	if err != nil {
		log.Fatalf("나이트 판을 짓지 못했다: %v", err)
	}

//line perec/perec.gw:135

//line perec/perec.gw:177
	adj := make(map[[2]string]bool)
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			adj[[2]string{v.Name, a.Tip.Name}] = true
		}
	}

//line perec/perec.gw:136
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

//line perec/perec.gw:193
	fmt.Fprint(out, "PEREC: 인생 사용법의 나이트 투어\n\n")
	fmt.Fprintf(out, "  판의 공식 이름은\n  %s\n", g.ID)
	fmt.Fprintf(out, "  이고 꼭짓점 %d개와 호 %d개를 가진다.\n\n", g.N, g.M)

//line perec/perec.gw:205
	chapterAt := make(map[string]int)
	var breaks [][2]int // 이웃이 아닌 이음의 (앞 장, 뒤 장)
	var repeats int
	for k, c := range tour {
		if _, seen := chapterAt[name(c)]; seen {
			repeats++
		}
		chapterAt[name(c)] = k + 1
		if k > 0 && !adj[[2]string{name(tour[k-1]), name(c)}] {
			breaks = append(breaks, [2]int{k, k + 1})
		}
	}

//line perec/perec.gw:221
	var missing []cell
	for y := 1; y <= 10; y++ {
		for x := 1; x <= 10; x++ {
			if _, seen := chapterAt[name(cell{x, y})]; !seen {
				missing = append(missing, cell{x, y})
			}
		}
	}

//line perec/perec.gw:234
	fmt.Fprint(out, "  장 번호 격자 (왼쪽 위가 (1,1), 맨 윗줄이 다락):\n\n")
	for y := 1; y <= 10; y++ {
		fmt.Fprint(out, "   ")
		for x := 1; x <= 10; x++ {
			if ch, seen := chapterAt[name(cell{x, y})]; seen {
				fmt.Fprintf(out, " %3d", ch)
			} else {
				fmt.Fprint(out, " ...")
			}
		}
		fmt.Fprint(out, "\n")
	}
	fmt.Fprint(out, "\n")

//line perec/perec.gw:252
	fmt.Fprintf(out, "  장: %d, 두 번 밟은 칸: %d\n", len(tour), repeats)
	for _, m := range missing {
		fmt.Fprintf(out, "  들르지 않은 칸: (%d,%d)  <- 클리나멘\n", m.x, m.y)
	}
	for _, b := range breaks {
		p, q := tour[b[0]-1], tour[b[1]-1]
		dx, dy := abs(p.x-q.x), abs(p.y-q.y)
		fmt.Fprintf(out,
			"  나이트가 아닌 수: %d장 (%d,%d) -> %d장 (%d,%d), 차이 (%d,%d)\n",
			b[0], p.x, p.y, b[1], q.x, q.y, dx, dy)
	}

//line perec/perec.gw:139

//line perec/perec.gw:320
	fmt.Fprint(out, "\nPEREC: 참으로 온전한 나이트 투어 (바른스도르프)\n\n")

//line perec/perec.gw:326
	rev := make(map[string]cell)
	for y := 1; y <= 10; y++ {
		for x := 1; x <= 10; x++ {
			rev[name(cell{x, y})] = cell{x, y}
		}
	}
	nbr := make(map[cell][]cell)
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			nbr[rev[v.Name]] = append(nbr[rev[v.Name]], rev[a.Tip.Name])
		}
	}

//line perec/perec.gw:344
	start := cell{6, 6}
	walked := map[cell]bool{start: true}
	full := []cell{start}
	for len(full) < 100 {
		cur := full[len(full)-1]
		next, fewest, found := cell{}, 99, false
		for _, n := range nbr[cur] {
			if walked[n] {
				continue
			}

//line perec/perec.gw:369
			onward := 0
			for _, m := range nbr[n] {
				if !walked[m] {
					onward++
				}
			}

//line perec/perec.gw:355
			if onward < fewest {
				fewest, next, found = onward, n, true
			}
		}
		if !found {
			break
		}
		walked[next] = true
		full = append(full, next)
	}

//line perec/perec.gw:380
	grid := make(map[cell]int)
	var flaws int
	for k, c := range full {
		grid[c] = k + 1
		if k > 0 && !adj[[2]string{name(full[k-1]), name(c)}] {
			flaws++
		}
	}

//line perec/perec.gw:395
	fmt.Fprint(out, "  걸음 번호 격자 (왼쪽 위가 (1,1), 맨 윗줄이 다락):\n\n")
	for y := 1; y <= 10; y++ {
		fmt.Fprint(out, "   ")
		for x := 1; x <= 10; x++ {
			fmt.Fprintf(out, " %3d", grid[cell{x, y}])
		}
		fmt.Fprint(out, "\n")
	}
	fmt.Fprint(out, "\n")

//line perec/perec.gw:389
	fmt.Fprintf(out, "  들른 칸: %d, 나이트가 아닌 수: %d\n", len(full), flaws)
	if len(full) == 100 && flaws == 0 {
		fmt.Fprint(out, "  => 100칸을 모두 도는 흠 없는 나이트 투어다 (클리나멘 없음).\n")
	}

//line perec/perec.gw:140

//line perec/perec.gw:603
	fmt.Fprint(out, "\nPEREC: 10차 그레코라틴 방진\n\n")

//line perec/perec.gw:612
	latinA, latinB := true, true
	for i := 0; i < 10; i++ {
		var rA, cA, rB, cB int
		for j := 0; j < 10; j++ {
			rA |= 1 << square[i][j][0]
			cA |= 1 << square[j][i][0]
			rB |= 1 << square[i][j][1]
			cB |= 1 << square[j][i][1]
		}
		if rA != 1023 || cA != 1023 {
			latinA = false
		}
		if rB != 1023 || cB != 1023 {
			latinB = false
		}
	}
	seen := make(map[[2]int]bool)
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			seen[square[i][j]] = true
		}
	}
	fmt.Fprintf(out, "  두 성분이 모두 라틴 방진인가?  A: %v, B: %v\n", latinA, latinB)
	fmt.Fprintf(out, "  100쌍이 모두 다른가(직교하는가)?  %v (서로 다른 쌍 %d개)\n",
		len(seen) == 100, len(seen))
	if latinA && latinB && len(seen) == 100 {
		fmt.Fprint(out, "  => 오일러가 있을 수 없다고 한 10차 방진이 여기 있다.\n\n")
	}

//line perec/perec.gw:644
	fmt.Fprint(out, "  방진 (칸마다 두 성분 ab):\n\n")
	for i := 0; i < 10; i++ {
		fmt.Fprint(out, "   ")
		for j := 0; j < 10; j++ {
			fmt.Fprintf(out, " %d%d", square[i][j][0], square[i][j][1])
		}
		fmt.Fprint(out, "\n")
	}
	fmt.Fprint(out, "\n")

//line perec/perec.gw:663
	animals := [10]string{"고양이", "개", "말", "여우", "곰", "사슴", "토끼", "늑대", "매", "쥐"}
	colours := [10]string{"빨강", "주황", "노랑", "초록", "파랑", "남색", "보라", "검정", "하양", "회색"}
	fmt.Fprint(out, "  한 쌍(동물, 색)을 장에 배정한 것 (앞의 여덟 장):\n\n")
	used := make(map[[2]int]bool)
	for k, c := range tour {
		p := square[c.y-1][c.x-1]
		used[p] = true
		if k < 8 {
			fmt.Fprintf(out, "  %2d장 (%d,%d): %s, %s\n",
				k+1, c.x, c.y, animals[p[0]], colours[p[1]])
		}
	}

//line perec/perec.gw:681
	fmt.Fprintf(out, "\n  쓰인 조합: %d가지 (100가지 가운데)\n", len(used))
	q := square[9][0] // |square[10-1][1-1]|, 클리나멘 칸 $(1,10)$
	fmt.Fprintf(out, "  빠진 조합: %s, %s  <- 클리나멘 칸 (1,10)의 몫\n",
		animals[q[0]], colours[q[1]])

//line perec/perec.gw:141
}
