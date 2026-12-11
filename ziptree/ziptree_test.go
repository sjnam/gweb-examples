//line ziptree/ziptree.gw:603
package ziptree

import (
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"unsafe"
)

//line ziptree/ziptree.gw:629
func insertRanked(t *zipTree, key, rank int) {
	if t.Contains(key) {
		return
	}
	t.root = insert(&node{key: key, rank: rank}, t.root)
}

//line ziptree/ziptree.gw:640
func shape(x *node) string {
	if x == nil {
		return "."
	}
	return fmt.Sprintf("%c%d(%s)(%s)", rune(x.key), x.rank, shape(x.left), shape(x.right))
}

//line ziptree/ziptree.gw:650
func draw(x *node, depth int, sb *strings.Builder) {
	if x == nil {
		return
	}
	draw(x.right, depth+1, sb)
	fmt.Fprintf(sb, "%s%c:%d\n", strings.Repeat("    ", depth), rune(x.key), x.rank)
	draw(x.left, depth+1, sb)
}

//line ziptree/ziptree.gw:662
func checkInvariants(x *node, lo, hi, prank int, isLeft bool) string {
	if x == nil {
		return ""
	}
	if x.key <= lo || x.key >= hi {
		return fmt.Sprintf("symmetric order violated: key %d", x.key)
	}
	if isLeft && x.rank >= prank || !isLeft && x.rank > prank {
		return fmt.Sprintf("heap order violated: key %d", x.key)
	}
	if m := checkInvariants(x.left, lo, x.key, x.rank, true); m != "" {
		return m
	}
	return checkInvariants(x.right, x.key, hi, x.rank, false)
}

//line ziptree/ziptree.gw:877
func insertRankedA(t *arenaTree, key int32, rank uint8) {
	if t.Contains(key) {
		return
	}
	t.root = t.insert(t.alloc(key, rank), t.root)
}

func (t *arenaTree) shape(i int32) string {
	if i == nilIdx {
		return "."
	}
	n := t.nodes[i]
	return fmt.Sprintf("%c%d(%s)(%s)", rune(n.key), n.rank, t.shape(n.left), t.shape(n.right))
}

func (t *prfTree) shape(x *pnode) string {
	if x == nil {
		return "."
	}
	return fmt.Sprintf("%c%d(%s)(%s)", rune(x.key), t.rank(x.key), t.shape(x.left), t.shape(x.right))
}

//line ziptree/ziptree.gw:766
func TestFigure1(t *testing.T) {
	const wantBefore = "F4(D2(.)(.))(S4(H2(G0(.)(.))" +
		"(M2(L1(J0(.)(.))(.))(.)))(X2(.)(.)))"
	const wantAfter = "F4(D2(.)(.))(S4(K3(H2(G0(.)(.))(J0(.)(.)))" +
		"(M2(L1(.)(.))(.)))(X2(.)(.)))"

	zt := &zipTree{}
	for _, kr := range []struct {
		key  rune
		rank int
	}{
		{'F', 4}, {'D', 2}, {'S', 4}, {'H', 2}, {'X', 2},
		{'G', 0}, {'M', 2}, {'L', 1}, {'J', 0},
	} {
		insertRanked(zt, int(kr.key), kr.rank)
	}

//line ziptree/ziptree.gw:788
	var sb strings.Builder
	draw(zt.root, 0, &sb)
	t.Logf("before inserting K:\n%s", sb.String())
	if got := shape(zt.root); got != wantBefore {
		t.Fatalf("left tree of Figure 1 differs\n  got:  %s\n  want: %s", got, wantBefore)
	}

//line ziptree/ziptree.gw:783

//line ziptree/ziptree.gw:799
	insertRanked(zt, 'K', 3)
	sb.Reset()
	draw(zt.root, 0, &sb)
	t.Logf("after inserting K (rank 3) -- unzipping:\n%s", sb.String())
	if got := shape(zt.root); got != wantAfter {
		t.Fatalf("right tree of Figure 1 differs\n  got:  %s\n  want: %s", got, wantAfter)
	}

//line ziptree/ziptree.gw:784

//line ziptree/ziptree.gw:812
	zt.Delete('K')
	if got := shape(zt.root); got != wantBefore {
		t.Fatalf("zipping did not restore the original tree\n  got:  %s\n  want: %s", got, wantBefore)
	}

//line ziptree/ziptree.gw:785
}

//line ziptree/ziptree.gw:824
func TestInvariants(t *testing.T) {
	zt := &zipTree{rng: rand.New(rand.NewSource(1))}
	ref := map[int]bool{}
	rng := rand.New(rand.NewSource(2))
	for i := 0; i < 100000; i++ {
		k := rng.Intn(500)
		switch rng.Intn(3) {
		case 0:
			zt.Insert(k)
			ref[k] = true
		case 1:
			zt.Delete(k)
			delete(ref, k)
		case 2:
			if zt.Contains(k) != ref[k] {
				t.Fatalf("membership mismatch: key %d", k)
			}
		}
		if msg := checkInvariants(zt.root, math.MinInt, math.MaxInt, math.MaxInt, false); msg != "" {
			t.Fatalf("after operation %d: %s", i, msg)
		}
	}

//line ziptree/ziptree.gw:850
	var got []int
	var walk func(*node)
	walk = func(x *node) {
		if x == nil {
			return
		}
		walk(x.left)
		got = append(got, x.key)
		walk(x.right)
	}
	walk(zt.root)

	want := make([]int, 0, len(ref))
	for k := range ref {
		want = append(want, k)
	}
	sort.Ints(want)
	if !slices.Equal(got, want) {
		t.Fatalf("contents differ: %d keys vs %d", len(got), len(want))
	}

//line ziptree/ziptree.gw:847
}

//line ziptree/ziptree.gw:908
func TestArenaMatchesPointer(t *testing.T) {
	pt := &zipTree{}
	at := newArenaTree(nil)
	rng := rand.New(rand.NewSource(3))
	live := map[int]bool{}
	for i := 0; i < 20000; i++ {
		key := rng.Intn(500)
		if rng.Intn(3) == 0 {
			if live[key] {
				pt.Delete(key)
				at.Delete(int32(key))
				delete(live, key)
			}
		} else if !live[key] {
			rank := 0
			for rng.Intn(2) == 1 {
				rank++
			}
			insertRanked(pt, key, rank)
			insertRankedA(at, int32(key), uint8(rank))
			live[key] = true
		}
		if got, want := at.shape(at.root), shape(pt.root); got != want {
			t.Fatalf("operation %d: shapes differ\n  arena:   %s\n  pointer: %s", i, got, want)
		}
	}
	t.Logf("final nodes %d, arena length %d, reusable slots %d",
		len(live), len(at.nodes), len(at.free))
}

//line ziptree/ziptree.gw:944
func TestPRFMatchesStored(t *testing.T) {
	pt := &zipTree{}
	rt := &prfTree{seed: 0x1234}
	rng := rand.New(rand.NewSource(11))
	live := map[int]bool{}
	for i := 0; i < 20000; i++ {
		key := rng.Intn(500)
		if rng.Intn(3) == 0 {
			if live[key] {
				pt.Delete(key)
				rt.Delete(key)
				delete(live, key)
			}
		} else if !live[key] {
			insertRanked(pt, key, rt.rank(key))
			rt.Insert(key)
			live[key] = true
		}
		if got, want := rt.shape(rt.root), shape(pt.root); got != want {
			t.Fatalf("operation %d: shapes differ\n  pseudorandom: %s\n  stored:       %s", i, got, want)
		}
	}
}

//line ziptree/ziptree.gw:972
func TestNodeSize(t *testing.T) {
	sn := unsafe.Sizeof(node{})  // pointers + stored rank
	sa := unsafe.Sizeof(anode{}) // arena (indices + byte rank)
	sp := unsafe.Sizeof(pnode{}) // pseudorandom (no rank)
	t.Logf("basic %dB -> arena %dB, pseudorandom %dB", sn, sa, sp)
	if sa >= sn || sp >= sn {
		t.Fatalf("a reduced node must not be larger: basic=%d arena=%d pseudorandom=%d", sn, sa, sp)
	}
}

//line ziptree/ziptree.gw:986
func buildPointer(n int) *zipTree {
	t := &zipTree{rng: rand.New(rand.NewSource(1))}
	for k := 0; k < n; k++ {
		t.Insert(k)
	}
	return t
}

func buildArena(n int) *arenaTree {
	t := newArenaTree(rand.New(rand.NewSource(1)))
	for k := 0; k < n; k++ {
		t.Insert(int32(k))
	}
	return t
}

//line ziptree/ziptree.gw:1008
func profile(build func() any) (mallocs uint64, gc uint32, heap uint64) {
	runtime.GC()
	var m0, m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m0)
	tree := build()
	runtime.ReadMemStats(&m1)
	runtime.GC()
	runtime.ReadMemStats(&m2)
	runtime.KeepAlive(tree)
	return m1.Mallocs - m0.Mallocs, m1.NumGC - m0.NumGC, m2.HeapAlloc - m0.HeapAlloc
}

//line ziptree/ziptree.gw:1025
func TestMemFootprint(t *testing.T) {
	const n = 1 << 20 // about a million nodes

	mP, gcP, hP := profile(func() any { return buildPointer(n) })
	mA, gcA, hA := profile(func() any { return buildArena(n) })

	t.Logf("pointer: %d object allocations, %d GCs, %dMiB retained", mP, gcP, hP>>20)
	t.Logf("arena:   %d object allocations, %d GCs, %dMiB retained", mA, gcA, hA>>20)
	if mA >= mP {
		t.Fatalf("the arena should allocate fewer objects: %d >= %d", mA, mP)
	}
	if hA >= hP {
		t.Fatalf("the arena should retain less heap: %d >= %d", hA, hP)
	}
}

//line ziptree/ziptree.gw:1044
func BenchmarkInsertPointer(b *testing.B) {
	b.ReportAllocs()
	t := &zipTree{rng: rand.New(rand.NewSource(1))}
	for i := 0; i < b.N; i++ {
		t.Insert(i)
	}
}

func BenchmarkInsertArena(b *testing.B) {
	b.ReportAllocs()
	t := newArenaTree(rand.New(rand.NewSource(1)))
	for i := 0; i < b.N; i++ {
		t.Insert(int32(i))
	}
}
