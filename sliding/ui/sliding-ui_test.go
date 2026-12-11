//line sliding/ui/sliding-ui.gw:1353
package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

//line sliding/ui/sliding-ui.gw:1373
func TestSpecRoundTrip(t *testing.T) {
	for _, ex := range examples {
		p, err := parseSpec(ex.spec)
		if err != nil {
			t.Fatalf("%s: %v", ex.Name, err)
		}
		spec, _, err := formatSpec(p)
		if err != nil {
			t.Fatalf("%s: %v", ex.Name, err)
		}
		if spec != ex.spec {
			t.Errorf("%s: 다시 적은 명세가 다르다\n%s\n%s", ex.Name, spec, ex.spec)
		}
	}
}

//line sliding/ui/sliding-ui.gw:1392
func TestSpecErrors(t *testing.T) {
	for _, spec := range []string{
		"2 x 2\n1 = 11\n1\n0\n",        // 블록 수가 다르다
		"2 x 2\n1 = 111\n1\n1\n",       // 판 밖으로 나간다
		"2 x 2\n1 = 1\n12\n21\n",       // 정의하지 않은 조각
		"2 x 2\n1 = 1\nx1\n1x\n",       // 막힌 칸이 다르다
		"20 x 20\n1 = 1\n1\n1\n",       // 판이 너무 크다
		"2 x 2\n1 = 01/11\n1\n1\n",     // 판 밖으로 나간다
		"2 x 2\n1 = 1\n11111\n11111\n", // 칸을 너무 많이 적었다
	} {
		if _, err := parseSpec(spec); err == nil {
			t.Errorf("이 명세를 받아들였다: %q", spec)
		}
	}
}

//line sliding/ui/sliding-ui.gw:1412
func TestSolveAndReplay(t *testing.T) {

//line sliding/ui/sliding-ui.gw:1454
	jobs = make(chan struct{}, 1)
	*engine = filepath.Join(t.TempDir(), "sliding")
	if out, err := exec.Command("go", "build", "-o", *engine, enginePkg).CombinedOutput(); err != nil {
		t.Skipf("엔진을 짓지 못했다: %v\n%s", err, out)
	}

//line sliding/ui/sliding-ui.gw:1414
	want := map[string][6]int{ // 방식마다의 최단 거리
		"이상한 예":    {20, 10, 4, 10, 4, 2},
		"여덟 퍼즐":    {31, 31, 31, anyD, anyD, anyD},
		"화용도(華容道)": {anyD, anyD, 81, anyD, anyD, anyD},
		"고리와 구슬":   {none, none, none, 2, 1, 1},

//line sliding/ui/sliding-ui.gw:1433
		"로이드의 함정":    {none, none, none, none, none, none},
		"쌍둥이의 도움":    {22, 22, 22, anyD, anyD, anyD},
		"feed a bed": {18, 18, 18, anyD, anyD, anyD},
		"아빠의 퍼즐":     {83, anyD, 59, anyD, anyD, anyD},
		"화용도보다 먼 길":  {169, anyD, 128, anyD, anyD, anyD},
		"막대 둘 바꾸기":   {86, anyD, 53, anyD, anyD, anyD},
		"깨진 하트":      {77, anyD, 48, anyD, anyD, anyD},
		"기차 뒤집기":     {42, anyD, 14, anyD, anyD, anyD},

//line sliding/ui/sliding-ui.gw:1420
	}
	for _, ex := range examples {
		for style := range 6 {

//line sliding/ui/sliding-ui.gw:1463
			p, err := parseSpec(ex.spec)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := json.Marshal(map[string]any{"puzzle": p, "style": style})
			req := httptest.NewRequest(http.MethodPost, "/api/solve", strings.NewReader(string(body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			serveSolve(rec, req)
			var last event
			sc := bufio.NewScanner(rec.Body)
			sc.Buffer(nil, 1<<24)
			for sc.Scan() {
				last = event{}
				if err := json.Unmarshal(sc.Bytes(), &last); err != nil {
					t.Fatal(err)
				}
			}

//line sliding/ui/sliding-ui.gw:1424

//line sliding/ui/sliding-ui.gw:1483
			w := want[ex.Name][style]
			switch {
			case w == none && last.Kind != "unsolvable":
				t.Errorf("%s 방식 %d: 답이 없어야 하는데 %s %d", ex.Name, style, last.Kind, last.D)
			case w != none && (last.Kind != "solved" || w != anyD && last.D != w):
				t.Errorf("%s 방식 %d: %d수여야 하는데 %s %d %s", ex.Name, style, w, last.Kind, last.D, last.Text)
			case w != none:

//line sliding/ui/sliding-ui.gw:1494
				for k, m := range last.Steps {
					if m.Path == nil {
						t.Errorf("%s 방식 %d: %d번째 수의 길을 찾지 못했다", ex.Name, style, k)
						continue
					}
					next := slices.Clone(last.Positions[k])
					for _, i := range m.Blocks {
						for _, e := range m.Path {
							next[i].R += e[0]
							next[i].C += e[1]
						}
					}
					if !slices.Equal(canonical(next), last.Positions[k+1]) {
						t.Errorf("%s 방식 %d: %d번째 수가 다음 배치로 이어지지 않는다", ex.Name, style, k)
					}
				}

//line sliding/ui/sliding-ui.gw:1491
			}

//line sliding/ui/sliding-ui.gw:1425
		}
	}
}

//line sliding/ui/sliding-ui.gw:1448
const (
	none = -1 // 답이 없다
	anyD = -2 // 거리를 따지지 않는다
)
