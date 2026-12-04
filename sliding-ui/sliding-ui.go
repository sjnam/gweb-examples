//line sliding-ui/sliding-ui.gw:61
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//line sliding-ui/sliding-ui.gw:142
const enginePkg = "github.com/sjnam/gweb-examples/sliding"

//line sliding-ui/sliding-ui.gw:262
const maxCells = 256 // 엔진의 |maxsize|

//line sliding-ui/sliding-ui.gw:287
const pieceNames = "123456789abcdef"

//line sliding-ui/sliding-ui.gw:342
const (
	empty   = -1 // 빈칸
	blocked = -2 // 영영 막힌 칸
)

//line sliding-ui/sliding-ui.gw:507
const unknown = -3 // 아직 정하지 않은 칸

//line sliding-ui/sliding-ui.gw:156
type Piece struct {
	Name    string   `json:"name"`    // 조각 이름, \.1부터 \.f까지 한 글자
	Pattern string   `json:"pattern"` // 0과 1의 무늬, 이를테면 \.{111/01}
	Cells   [][2]int `json:"cells"`   // 기준 칸에서 잰 칸들
}

//line sliding-ui/sliding-ui.gw:166
type Block struct {
	T string `json:"t"` // 조각 이름
	R int    `json:"r"` // 기준 칸의 행
	C int    `json:"c"` // 기준 칸의 열
}

//line sliding-ui/sliding-ui.gw:177
type Puzzle struct {
	Title  string   `json:"title"`
	Rows   int      `json:"rows"`
	Cols   int      `json:"cols"`
	Pieces []Piece  `json:"pieces"`
	Obst   [][2]int `json:"obst"` // 막힌 칸들의 (행, 열)
	Start  []Block  `json:"start"`
	Goal   []Block  `json:"goal"`
}

//line sliding-ui/sliding-ui.gw:190
type shapes map[string][][2]int

//line sliding-ui/sliding-ui.gw:587
type event struct {
	Kind      string    `json:"kind"`
	D         int       `json:"d"`
	Count     int64     `json:"count,omitempty"`
	Text      string    `json:"text,omitempty"`
	Positions [][]Block `json:"positions,omitempty"` // 풀이의 배치들
	Steps     []Move    `json:"steps,omitempty"`     // 배치 사이의 수들
}

//line sliding-ui/sliding-ui.gw:855
type Move struct {
	Blocks []int    `json:"blocks"` // 움직인 블록들
	Path   [][2]int `json:"path"`   // 한 칸씩의 걸음들
}

//line sliding-ui/sliding-ui.gw:1037
type example struct {
	Name   string  `json:"name"`
	Style  int     `json:"style"` // 권하는 방식
	Note   string  `json:"note"`
	Puzzle *Puzzle `json:"puzzle"`
	spec   string
}

//line sliding-ui/sliding-ui.gw:1290
type errorReply struct {
	Error string `json:"error"`
}

//line sliding-ui/sliding-ui.gw:108
var (
	addr    = flag.String("addr", "localhost:8080", "서버가 들을 주소")
	engine  = flag.String("engine", "", "엔진 sliding의 실행 파일(비우면 지어 쓴다)")
	timeout = flag.Duration("timeout", 10*time.Minute, "풀이 한 번에 허락하는 시간")
	maxJobs = flag.Int("jobs", 2, "동시에 돌릴 수 있는 엔진의 수")
	jobs    chan struct{} // 도는 엔진마다 한 자리를 차지하는 세마포어
)

//line sliding-ui/sliding-ui.gw:453
var sizeLine = regexp.MustCompile(`^\s*(\d+)\s*x\s*(\d+)(.*)$`)

//line sliding-ui/sliding-ui.gw:709
var (
	countLine = regexp.MustCompile(`^[0-9a-f]+ 외 (\d+)개\.$`)
	firstLine = regexp.MustCompile(`^[0-9a-f]+\.$`)

//line sliding-ui/sliding-ui.gw:712
)

//line sliding-ui/sliding-ui.gw:746
var boardLine = regexp.MustCompile(`^\d+:$`)

//line sliding-ui/sliding-ui.gw:1058
var examples = []example{
	{Name: "이상한 예", Style: 2,
		Note: "커누스가 본문에 든 퍼즐. 방식 0부터 5까지 20, 10, 4, 10, 4, 2수에 풀린다.",
		spec: "5 x 5 (a silly example)\n" +
			"1 = 111/01\n2 = 101/111\n3 = 1\n" +
			"1xx200000000033\n000xx00033001002\n"},

//line sliding-ui/sliding-ui.gw:1072
	{Name: "여덟 퍼즐", Style: 0,
		Note: "한 칸짜리 조각 여덟 종류. 가장 어려운 처음 배치로, 방식 0에서 31수가 걸린다.",
		spec: "3 x 3 eight puzzle\n" +
			"1 = 1\n2 = 1\n3 = 1\n4 = 1\n5 = 1\n6 = 1\n7 = 1\n8 = 1\n" +
			"867254301\n12345678\n"},

//line sliding-ui/sliding-ui.gw:1084
	{Name: "로이드의 함정", Style: 0,
		Note: "마지막 두 조각만 바꾸면 된다. 쉬워 보이지만 어느 방식으로도 답이 없다.",
		spec: "3 x 3 Loyd's trap\n" +
			"1 = 1\n2 = 1\n3 = 1\n4 = 1\n5 = 1\n6 = 1\n7 = 1\n8 = 1\n" +
			"12345687\n12345678\n"},

//line sliding-ui/sliding-ui.gw:1095
	{Name: "쌍둥이의 도움", Style: 0,
		Note: "로이드의 함정에서 2를 1로 바꾸었을 뿐인데 22수 만에 풀린다. 쌍둥이가 몰래 자리를 바꾼다.",
		spec: "3 x 3 twins to the rescue\n" +
			"1 = 1\n3 = 1\n4 = 1\n5 = 1\n6 = 1\n7 = 1\n8 = 1\n" +
			"11345687\n11345678\n"},

//line sliding-ui/sliding-ui.gw:1107
	{Name: "feed a bed", Style: 0,
		Note: "글자를 밀어 deadbeef로 바꾼다. 18수.",
		spec: "3 x 3 feed a bed\n" +
			"a = 1\nb = 1\nd = 1\ne = 1\nf = 1\n" +
			"feedabed\ndeadbeef\n"},

//line sliding-ui/sliding-ui.gw:1120
	{Name: "화용도(華容道)", Style: 2,
		Note: "큰 조각을 아래 가운데 출구로 빼낸다. 방식 2로 81수.",
		spec: "5 x 4 Huarong Dao\n" +
			"1 = 11/11\n2 = 1/1\n3 = 11\n4 = 1\n" +
			"212232444004\n22223444104\n"},

//line sliding-ui/sliding-ui.gw:1130
	{Name: "아빠의 퍼즐", Style: 2,
		Note: "큰 조각을 왼쪽 아래 구석으로 내린다. 방식 2로 59수.",
		spec: "5 x 4 Dad's Puzzler\n" +
			"1 = 11/11\n2 = 1/1\n3 = 11\n4 = 1\n" +
			"13344002233\n22330044133\n"},

//line sliding-ui/sliding-ui.gw:1142
	{Name: "화용도보다 먼 길", Style: 2,
		Note: "화용도처럼 큰 조각을 아래 가운데로 빼내지만 방식 2로 128수가 든다. 이런 판 가운데 가장 어렵다.",
		spec: "5 x 4 the long way out\n" +
			"1 = 11/11\n2 = 1/1\n3 = 11\n4 = 1\n" +
			"410240332434\n442233301404\n"},

//line sliding-ui/sliding-ui.gw:1153
	{Name: "막대 둘 바꾸기", Style: 2,
		Note: "막대 둘의 자리만 맞바꾸면 된다. 조각은 다섯뿐인데 방식 2로 53수.",
		spec: "4 x 4 swap two bars\n" +
			"1 = 11\n2 = 11\n3 = 10/11\n4 = 1\n" +
			"031002304\n032001304\n"},

//line sliding-ui/sliding-ui.gw:1163
	{Name: "깨진 하트", Style: 2,
		Note: "두 쪽으로 깨진 하트를 가운데에 다시 맞춘다. 방식 2로 48수.",
		spec: "6 x 5 broken heart\n" +
			"1 = 010/111/011/001\n2 = 10/11/10\n3 = 11\n4 = 1/1\n5 = 1\n" +
			"342535105303\n5345030010205033\n"},

//line sliding-ui/sliding-ui.gw:1174
	{Name: "기차 뒤집기", Style: 2,
		Note: "한 칸짜리 대피선 하나로 화물칸 넷의 차례를 거꾸로 뒤집는다. 방식 2로 14수.",
		spec: "2 x 7 reverse the train\n" +
			"1 = 1\n2 = 1\n3 = 1\n4 = 1\n" +
			"xxx0xxx1234\nxxx0xxx4321\n"},

//line sliding-ui/sliding-ui.gw:1186
	{Name: "고리와 구슬", Style: 4,
		Note: "고리와 구슬이 서로 걸려 따로는 못 움직인다. 방식 0~2로는 답이 없고, 초조각 방식이면 풀린다.",
		spec: "3 x 5 ring and bead\n" +
			"1 = 111/101/111\n2 = 1\n" +
			"1002\n001002\n"},

//line sliding-ui/sliding-ui.gw:1065
}

//line sliding-ui/sliding-ui.gw:1198
//go:embed web
var webFiles embed.FS

//line sliding-ui/sliding-ui.gw:195
func (p *Puzzle) inside(r, c int) bool {
	return r >= 0 && r < p.Rows && c >= 0 && c < p.Cols
}

//line sliding-ui/sliding-ui.gw:206
func canonical(bs []Block) []Block {
	cs := slices.Clone(bs)
	slices.SortFunc(cs, func(x, y Block) int {
		return cmp.Or(cmp.Compare(x.R, y.R), cmp.Compare(x.C, y.C))
	})
	return cs
}

//line sliding-ui/sliding-ui.gw:225
func formatSpec(p *Puzzle) (string, shapes, error) {

//line sliding-ui/sliding-ui.gw:253
	if p.Rows <= 0 || p.Cols <= 0 || p.Rows*p.Cols > maxCells {
		return "", nil, fmt.Errorf("판의 크기가 옳지 않다(%d x %d, 칸은 1개부터 %d개까지)",
			p.Rows, p.Cols, maxCells)
	}
	if len(p.Start) == 0 {
		return "", nil, fmt.Errorf("처음 배치에 블록이 하나도 없다")
	}

//line sliding-ui/sliding-ui.gw:227
	sh, err := shapeMap(p)
	if err != nil {
		return "", nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d x %d %s\n", p.Rows, p.Cols, strings.Join(strings.Fields(p.Title), " "))
	for _, q := range p.Pieces {
		fmt.Fprintf(&b, "%s = %s\n", q.Name, q.Pattern)
	}
	balance := map[string][2]int{}
	for i, bs := range [][]Block{p.Start, p.Goal} {
		own, err := paint(p, sh, bs)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %v", [2]string{"처음 배치", "마지막 배치"}[i], err)
		}

//line sliding-ui/sliding-ui.gw:371
		line := make([]byte, 0, p.Rows*p.Cols)
		for r := range p.Rows {
			for c := range p.Cols {
				switch k := own[r][c]; {
				case k == empty:
					line = append(line, '0')
				case k == blocked:
					line = append(line, 'x')
				case bs[k].R == r && bs[k].C == c:
					line = append(line, bs[k].T[0])
				}
			}
		}
		b.Write(bytes.TrimRight(line, "0"))
		b.WriteByte('\n')

//line sliding-ui/sliding-ui.gw:243

//line sliding-ui/sliding-ui.gw:392
		for _, x := range bs {
			n := balance[x.T]
			n[i]++
			balance[x.T] = n
		}

//line sliding-ui/sliding-ui.gw:244
	}

//line sliding-ui/sliding-ui.gw:399
	for _, q := range p.Pieces {
		if n := balance[q.Name]; n[0] != n[1] {
			return "", nil, fmt.Errorf("블록 수가 다르다(조각 %s, 처음 배치 %d개, 마지막 배치 %d개)",
				q.Name, n[0], n[1])
		}
	}

//line sliding-ui/sliding-ui.gw:246
	return b.String(), sh, nil
}

//line sliding-ui/sliding-ui.gw:269
func shapeMap(p *Puzzle) (shapes, error) {
	sh := shapes{}
	for i := range p.Pieces {
		q := &p.Pieces[i]
		if len(q.Name) != 1 || !strings.Contains(pieceNames, q.Name) {
			return nil, fmt.Errorf("조각 이름은 1부터 f까지의 한 글자여야 한다(%q)", q.Name)
		}
		if sh[q.Name] != nil {
			return nil, fmt.Errorf("같은 조각을 두 번 정의했다(조각 %s)", q.Name)
		}
		var cells [][2]int

//line sliding-ui/sliding-ui.gw:293
		var base [2]int
		r, c := 0, 0
		for _, ch := range q.Pattern {
			switch ch {
			case '1':
				if cells == nil {
					base = [2]int{r, c}
				}
				cells = append(cells, [2]int{r - base[0], c - base[1]})
				c++
			case '0':
				c++
			case '/':
				r, c = r+1, 0
			default:
				return nil, fmt.Errorf("무늬에 잘못된 글자가 있다(조각 %s, %q)", q.Name, ch)
			}
		}
		if cells == nil {
			return nil, fmt.Errorf("무늬가 비었다(조각 %s)", q.Name)
		}

//line sliding-ui/sliding-ui.gw:281
		q.Cells, sh[q.Name] = cells, cells
	}
	return sh, nil
}

//line sliding-ui/sliding-ui.gw:324
func paint(p *Puzzle, sh shapes, bs []Block) ([][]int, error) {
	own := make([][]int, p.Rows)
	for r := range own {
		own[r] = slices.Repeat([]int{empty}, p.Cols)
	}
	for _, o := range p.Obst {
		if !p.inside(o[0], o[1]) {
			return nil, fmt.Errorf("막힌 칸이 판 밖에 있다(%d, %d)", o[0], o[1])
		}
		own[o[0]][o[1]] = blocked
	}
	for k, b := range bs {

//line sliding-ui/sliding-ui.gw:348
		cells := sh[b.T]
		if cells == nil {
			return nil, fmt.Errorf("정의하지 않은 조각이 있다(%q)", b.T)
		}
		for _, e := range cells {
			r, c := b.R+e[0], b.C+e[1]
			switch {
			case !p.inside(r, c):
				return nil, fmt.Errorf("블록이 판 밖으로 나간다(조각 %s, 기준 칸 %d행 %d열)", b.T, b.R, b.C)
			case own[r][c] == blocked:
				return nil, fmt.Errorf("블록이 막힌 칸에 놓였다(조각 %s, %d행 %d열)", b.T, r, c)
			case own[r][c] != empty:
				return nil, fmt.Errorf("두 블록이 겹친다(%d행 %d열)", r, c)
			}
			own[r][c] = k
		}

//line sliding-ui/sliding-ui.gw:337
	}
	return own, nil
}

//line sliding-ui/sliding-ui.gw:418
func parseSpec(text string) (*Puzzle, error) {
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
	p := new(Puzzle)

//line sliding-ui/sliding-ui.gw:444
	m := sizeLine.FindStringSubmatch(lines[0])
	if m == nil {
		return nil, fmt.Errorf("첫 줄은 `rows x cols'로 시작해야 한다")
	}
	p.Rows, _ = strconv.Atoi(m[1])
	p.Cols, _ = strconv.Atoi(m[2])
	p.Title = strings.TrimSpace(m[3])

//line sliding-ui/sliding-ui.gw:422
	n := 1 // 다음에 읽을 줄

//line sliding-ui/sliding-ui.gw:459
	for ; n < len(lines); n++ {
		l := lines[n]
		if l == "" {
			continue
		}
		if len(l) < 4 || l[1] != ' ' || l[2] != '=' || l[3] != ' ' {
			break
		}
		name := l[:1]
		if !strings.Contains(pieceNames, name) {
			return nil, fmt.Errorf("조각 이름이 잘못되었다(%s)", name)
		}
		if !slices.ContainsFunc(p.Pieces, func(q Piece) bool { return q.Name == name }) {
			p.Pieces = append(p.Pieces, Piece{Name: name, Pattern: strings.TrimSpace(l[4:])})
		}
	}

//line sliding-ui/sliding-ui.gw:424
	sh, err := shapeMap(p)
	if err != nil {
		return nil, err
	}
	var xs [2][][2]int // 두 배치의 막힌 칸들
	for i, bs := range []*[]Block{&p.Start, &p.Goal} {
		line := ""

//line sliding-ui/sliding-ui.gw:480
		if n+i < len(lines) {
			line = strings.TrimSpace(lines[n+i])
		} else if i == 1 && n < len(lines) {
			line = strings.TrimSpace(lines[n])
		}

//line sliding-ui/sliding-ui.gw:432

//line sliding-ui/sliding-ui.gw:490
		own := make([]int, p.Rows*p.Cols)
		for j := range own {
			own[j] = unknown
		}
		j := 0
		for _, ch := range []byte(line) {
			for j < len(own) && own[j] != unknown {
				j++
			}
			if j == len(own) {
				return nil, fmt.Errorf("배치 %q에 칸을 너무 많이 적었다", line)
			}
			r, c := j/p.Cols, j%p.Cols

//line sliding-ui/sliding-ui.gw:510
			switch name := string(ch); {
			case ch == '0':
				own[j] = empty
			case ch == 'x':
				own[j] = blocked
				xs[i] = append(xs[i], [2]int{r, c})
			case sh[name] != nil:
				k := len(*bs)
				*bs = append(*bs, Block{T: name, R: r, C: c})
				for _, e := range sh[name] {
					rr, cc := r+e[0], c+e[1]
					if !p.inside(rr, cc) || own[rr*p.Cols+cc] != unknown {
						return nil, fmt.Errorf("배치 %q에서 블록이 넘친다(조각 %s, 기준 칸 %d행 %d열)", line, name, r, c)
					}
					own[rr*p.Cols+cc] = k
				}
			case strings.Contains(pieceNames, name):
				return nil, fmt.Errorf("배치 %q에 정의하지 않은 조각이 있다(%s)", line, name)
			default:
				return nil, fmt.Errorf("배치 %q에 잘못된 글자가 있다(%q)", line, ch)
			}

//line sliding-ui/sliding-ui.gw:504
		}

//line sliding-ui/sliding-ui.gw:433
	}

//line sliding-ui/sliding-ui.gw:535
	if !slices.Equal(xs[0], xs[1]) {
		return nil, fmt.Errorf("막힌 칸(x)들의 자리가 두 배치에서 다르다")
	}
	p.Obst = xs[0]

//line sliding-ui/sliding-ui.gw:435
	if _, _, err := formatSpec(p); err != nil {
		return nil, err
	}
	return p, nil
}

//line sliding-ui/sliding-ui.gw:555
func serveSolve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Puzzle Puzzle `json:"puzzle"`
		Style  int    `json:"style"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	p := &req.Puzzle
	spec, sh, err := formatSpec(p)
	if err == nil && (req.Style < 0 || req.Style > 5) {
		err = fmt.Errorf("방식은 0부터 5까지다(%d)", req.Style)
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorReply{err.Error()})
		return
	}

//line sliding-ui/sliding-ui.gw:599
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	enc := json.NewEncoder(w)
	flusher, _ := w.(http.Flusher)
	send := func(e event) {
		enc.Encode(e)
		if flusher != nil {
			flusher.Flush()
		}
	}

//line sliding-ui/sliding-ui.gw:573

//line sliding-ui/sliding-ui.gw:613
	select {
	case jobs <- struct{}{}:
	default:
		send(event{Kind: "wait"})
		select {
		case jobs <- struct{}{}:
		case <-r.Context().Done():
			return
		}
	}
	defer func() { <-jobs }()

//line sliding-ui/sliding-ui.gw:574

//line sliding-ui/sliding-ui.gw:628
	ctx, cancel := context.WithTimeout(r.Context(), *timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, *engine, strconv.Itoa(req.Style))
	cmd.Stdin = strings.NewReader(spec)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		send(event{Kind: "error", Text: "엔진을 띄우지 못했다: " + err.Error()})
		return
	}
	send(event{Kind: "start"})

//line sliding-ui/sliding-ui.gw:575

//line sliding-ui/sliding-ui.gw:674
	sc := bufio.NewScanner(out)
	boards := map[int][][]byte{} // 풀이의 가운데 배치들의 그림
	level, solved, gaveUp := 0, -1, false
	for sc.Scan() {
		line := sc.Text()
		switch {

//line sliding-ui/sliding-ui.gw:695
		case strings.HasPrefix(line, "*** 거리 "):
			level, _ = strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(line, "*** 거리 "), ":"))
			send(event{Kind: "level", D: level})

//line sliding-ui/sliding-ui.gw:681

//line sliding-ui/sliding-ui.gw:702
		case countLine.MatchString(line):
			n, _ := strconv.ParseInt(countLine.FindStringSubmatch(line)[1], 10, 64)
			send(event{Kind: "count", D: level, Count: n + 1})
		case firstLine.MatchString(line):
			send(event{Kind: "count", D: level, Count: 1})

//line sliding-ui/sliding-ui.gw:682

//line sliding-ui/sliding-ui.gw:718
		case strings.HasSuffix(line, "... 풀었다!"):
			if solved < 0 {
				solved = level
			}
		case strings.HasPrefix(line, "농담이겠지"):
			solved = 0

//line sliding-ui/sliding-ui.gw:683

//line sliding-ui/sliding-ui.gw:729
		case boardLine.MatchString(line):
			k, _ := strconv.Atoi(strings.TrimSuffix(line, ":"))
			g := make([][]byte, p.Rows)
			for i := range g {
				sc.Scan() // 이어짐을 보이는 줄
				sc.Scan()
				t := sc.Text()
				g[i] = bytes.Repeat([]byte{'x'}, p.Cols)
				for c := range g[i] {
					if 2*c+1 < len(t) && t[2*c+1] != ' ' {
						g[i][c] = t[2*c+1]
					}
				}
			}
			boards[k] = g

//line sliding-ui/sliding-ui.gw:684

//line sliding-ui/sliding-ui.gw:749
		case strings.HasPrefix(line, "(안타깝게도 수준 "):
			send(event{Kind: "restart", D: level})

//line sliding-ui/sliding-ui.gw:685
		case strings.HasPrefix(line, "아직 답을 못 찾았다"):
			gaveUp = true
		}
	}

//line sliding-ui/sliding-ui.gw:576

//line sliding-ui/sliding-ui.gw:757
	err = cmd.Wait()
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		send(event{Kind: "error", Text: fmt.Sprintf("시간(%v)이 다 되어 엔진을 멈추었다", *timeout)})
	case r.Context().Err() != nil:
	// 손님이 떠났으니 알릴 데가 없다
	//
//line sliding-ui/sliding-ui.gw:762
//line sliding-ui/sliding-ui.gw:763
	case err != nil:
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		send(event{Kind: "error", Text: "엔진이 멈추었다: " + msg})
	case solved >= 0:

//line sliding-ui/sliding-ui.gw:783
		pos := make([][]Block, solved+1)
		pos[0], pos[solved] = canonical(p.Start), canonical(p.Goal)
		for k := 1; k < solved; k++ {
			g := boards[k]
			if g == nil {
				send(event{Kind: "error", Text: fmt.Sprintf("엔진이 %d번째 배치를 찍지 않았다", k)})
				return
			}

//line sliding-ui/sliding-ui.gw:806
			taken := make([][]bool, p.Rows)
			for r := range taken {
				taken[r] = make([]bool, p.Cols)
			}
			for r := range p.Rows {
				for c := range p.Cols {
					if ch := g[r][c]; ch != '0' && ch != 'x' && !taken[r][c] {
						for _, e := range sh[string(ch)] {
							rr, cc := r+e[0], c+e[1]
							if !p.inside(rr, cc) || taken[rr][cc] || g[rr][cc] != ch {
								send(event{Kind: "error", Text: fmt.Sprintf("엔진이 찍은 %d번째 배치를 읽지 못했다", k)})
								return
							}
							taken[rr][cc] = true
						}
						pos[k] = append(pos[k], Block{T: string(ch), R: r, C: c})
					}
				}
			}

//line sliding-ui/sliding-ui.gw:792
		}
		steps := make([]Move, solved)
		for k := range steps {
			steps[k] = recoverMove(p, sh, pos[k], pos[k+1], req.Style)
		}
		send(event{Kind: "solved", D: solved, Positions: pos, Steps: steps})

//line sliding-ui/sliding-ui.gw:771
	case gaveUp:
		send(event{Kind: "giveup", D: level})
	default:
		send(event{Kind: "unsolvable", D: level - 1})
	}

//line sliding-ui/sliding-ui.gw:577
}

//line sliding-ui/sliding-ui.gw:865
func recoverMove(p *Puzzle, sh shapes, a, b []Block, style int) Move {
	own, err := paint(p, sh, a)
	if err != nil {
		return Move{}
	}

//line sliding-ui/sliding-ui.gw:885
	inB := map[Block]int{}
	for _, x := range b {
		inB[x]++
	}
	var lone []int
	for i, x := range a {
		if inB[x] > 0 {
			inB[x]--
		} else {
			lone = append(lone, i)
		}
	}
	if len(lone) == 0 {
		return Move{} // 두 배치가 같다
	}

//line sliding-ui/sliding-ui.gw:871

//line sliding-ui/sliding-ui.gw:902
	var cand [][2]int
	x := a[lone[0]]
	for _, y := range b {
		if d := [2]int{y.R - x.R, y.C - x.C}; y.T == x.T && d != ([2]int{}) && !slices.Contains(cand, d) {
			cand = append(cand, d)
		}
	}
	slices.SortFunc(cand, func(u, v [2]int) int {
		return cmp.Or(cmp.Compare(abs(u[0])+abs(u[1]), abs(v[0])+abs(v[1])),
			cmp.Compare(u[0], v[0]), cmp.Compare(u[1], v[1]))
	})

//line sliding-ui/sliding-ui.gw:872
next:
	for _, d := range cand {

//line sliding-ui/sliding-ui.gw:926
		in := make([]bool, len(a))
		var s []int
		for _, i := range lone {
			in[i], s = true, append(s, i)
		}
		for q := 0; q < len(s); q++ {
			x := a[s[q]]
			for _, e := range sh[x.T] {
				r, c := x.R+e[0]+d[0], x.C+e[1]+d[1]
				if !p.inside(r, c) || own[r][c] == blocked {
					continue next
				}
				if k := own[r][c]; k >= 0 && !in[k] {
					in[k], s = true, append(s, k)
				}
			}
		}

//line sliding-ui/sliding-ui.gw:875

//line sliding-ui/sliding-ui.gw:947
		if style < 3 && len(s) != 1 {
			continue
		}
		moved := slices.Clone(a)
		for _, i := range s {
			moved[i].R += d[0]
			moved[i].C += d[1]
		}
		if !slices.Equal(canonical(moved), b) {
			continue
		}

//line sliding-ui/sliding-ui.gw:876

//line sliding-ui/sliding-ui.gw:967
		dirs := [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
		switch style % 3 {
		case 0:
			if abs(d[0])+abs(d[1]) != 1 {
				continue
			}
		case 1:
			if d[0] != 0 && d[1] != 0 {
				continue
			}
			dirs = [][2]int{{cmp.Compare(d[0], 0), cmp.Compare(d[1], 0)}}
		}

//line sliding-ui/sliding-ui.gw:987
		prev := map[[2]int][2]int{{0, 0}: {0, 0}}
		queue := [][2]int{{0, 0}}
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
		step:
			for _, e := range dirs {
				v := [2]int{u[0] + e[0], u[1] + e[1]}
				if _, seen := prev[v]; seen {
					continue
				}

//line sliding-ui/sliding-ui.gw:1008
				for _, i := range s {
					x := a[i]
					for _, e := range sh[x.T] {
						r, c := x.R+e[0]+v[0], x.C+e[1]+v[1]
						if !p.inside(r, c) {
							continue step
						}
						if k := own[r][c]; k == blocked || k >= 0 && !in[k] {
							continue step
						}
					}
				}

//line sliding-ui/sliding-ui.gw:999
				prev[v] = u
				queue = append(queue, v)
			}
		}

//line sliding-ui/sliding-ui.gw:980
		if _, ok := prev[d]; ok {

//line sliding-ui/sliding-ui.gw:1022
			var path [][2]int
			for v := d; v != ([2]int{}); v = prev[v] {
				u := prev[v]
				path = append(path, [2]int{v[0] - u[0], v[1] - u[1]})
			}
			slices.Reverse(path)
			slices.Sort(s)
			return Move{Blocks: s, Path: path}

//line sliding-ui/sliding-ui.gw:982
		}

//line sliding-ui/sliding-ui.gw:877
	}
	return Move{}
}

//line sliding-ui/sliding-ui.gw:915
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

//line sliding-ui/sliding-ui.gw:1246
func serveExamples(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, examples)
}

//line sliding-ui/sliding-ui.gw:1253
func serveParse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Spec string `json:"spec"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	p, err := parseSpec(req.Spec)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorReply{err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, p)
}

//line sliding-ui/sliding-ui.gw:1272
func serveFormat(w http.ResponseWriter, r *http.Request) {
	var p Puzzle
	if !readJSON(w, r, &p) {
		return
	}
	spec, _, err := formatSpec(&p)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorReply{err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Spec string `json:"spec"`
	}{spec})
}

//line sliding-ui/sliding-ui.gw:1299
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, errorReply{"본문은 JSON이어야 한다"})
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, errorReply{"요청을 읽지 못했다: " + err.Error()})
		return false
	}
	return true
}

//line sliding-ui/sliding-ui.gw:1312
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

//line sliding-ui/sliding-ui.gw:94
func main() {

//line sliding-ui/sliding-ui.gw:117
	flag.Parse()
	jobs = make(chan struct{}, max(*maxJobs, 1))

//line sliding-ui/sliding-ui.gw:96

//line sliding-ui/sliding-ui.gw:125
	if *engine == "" {
		dir, err := os.MkdirTemp("", "sliding-ui")
		if err != nil {
			log.Fatal(err)
		}
		defer os.RemoveAll(dir)
		*engine = filepath.Join(dir, "sliding")
		log.Printf("엔진을 짓는다: go build %s", enginePkg)
		cmd := exec.Command("go", "build", "-o", *engine, enginePkg)
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			os.RemoveAll(dir)
			log.Fatalf("엔진을 짓지 못했다(%v). -engine으로 실행 파일을 알려 달라.", err)
		}
	}

//line sliding-ui/sliding-ui.gw:97

//line sliding-ui/sliding-ui.gw:1046
	for i := range examples {
		p, err := parseSpec(examples[i].spec)
		if err != nil {
			log.Fatalf("예제를 읽지 못했다(%s): %v", examples[i].Name, err)
		}
		examples[i].Puzzle = p
	}

//line sliding-ui/sliding-ui.gw:98

//line sliding-ui/sliding-ui.gw:1206
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /api/examples", serveExamples)
	mux.HandleFunc("POST /api/parse", serveParse)
	mux.HandleFunc("POST /api/format", serveFormat)
	mux.HandleFunc("POST /api/solve", serveSolve)
	handler := http.NewCrossOriginProtection().Handler(mux)

//line sliding-ui/sliding-ui.gw:99

//line sliding-ui/sliding-ui.gw:1224
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: *addr, Handler: handler,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
		close(done)
	}()
	log.Printf("브라우저로 http://%s/ 를 열어 달라.", *addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Print(err)
		return
	}
	<-done

//line sliding-ui/sliding-ui.gw:100
}
