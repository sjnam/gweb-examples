//line ziptree/ziptree.gw:41
package ziptree

import (
	"math/bits"
	"math/rand"
)

//line ziptree/ziptree.gw:64
type node struct {
	key         int
	rank        int
	left, right *node
}

type zipTree struct {
	root *node
	rng  *rand.Rand
}

//line ziptree/ziptree.gw:89
func (t *zipTree) randomRank() int {
	k := 0
	for t.rng.Intn(2) == 1 { // heads: keep going
		k++
	}
	return k
}

//line ziptree/ziptree.gw:107
func (t *zipTree) Contains(key int) bool {
	for x := t.root; x != nil; {
		switch {
		case key == x.key:
			return true
		case key < x.key:
			x = x.left
		default:
			x = x.right
		}
	}
	return false
}

//line ziptree/ziptree.gw:140
func insert(x, root *node) *node {
	if root == nil {
		return x
	}
	if x.key < root.key {
		if insert(x, root.left) == x {
			if x.rank < root.rank {
				root.left = x
			} else {
				root.left = x.right
				x.right = root
				return x
			}
		}
	} else {
		if insert(x, root.right) == x {
			if x.rank <= root.rank {
				root.right = x
			} else {
				root.right = x.left
				x.left = root
				return x
			}
		}
	}
	return root
}

//line ziptree/ziptree.gw:174
func (t *zipTree) Insert(key int) {
	if t.Contains(key) {
		return
	}
	x := &node{key: key, rank: t.randomRank()}
	t.root = insert(x, t.root)
}

//line ziptree/ziptree.gw:192
func zip(x, y *node) *node {
	if x == nil {
		return y
	}
	if y == nil {
		return x
	}
	if x.rank < y.rank {
		y.left = zip(x, y.left)
		return y
	}
	x.right = zip(x.right, y)
	return x
}

//line ziptree/ziptree.gw:222
func deleteNode(key int, root *node) *node {
	if key == root.key {
		return zip(root.left, root.right)
	}
	if key < root.key {
		if key == root.left.key {
			root.left = zip(root.left.left, root.left.right)
		} else {
			deleteNode(key, root.left)
		}
	} else {
		if key == root.right.key {
			root.right = zip(root.right.left, root.right.right)
		} else {
			deleteNode(key, root.right)
		}
	}
	return root
}

//line ziptree/ziptree.gw:243
func (t *zipTree) Delete(key int) {
	if !t.Contains(key) {
		return
	}
	t.root = deleteNode(key, t.root)
}

//line ziptree/ziptree.gw:268
const nilIdx = -1 // the sentinel for an empty child

type anode struct {
	key         int32
	left, right int32 // indices of the children (none if |nilIdx|)
	rank        uint8
}

type arenaTree struct {
	nodes []anode // the arena holding every node
	free  []int32 // slots emptied by deletion, to be reused
	root  int32
	rng   *rand.Rand
}

func newArenaTree(rng *rand.Rand) *arenaTree {
	return &arenaTree{root: nilIdx, rng: rng}
}

//line ziptree/ziptree.gw:292
func (t *arenaTree) alloc(key int32, rank uint8) int32 {
	x := anode{key: key, left: nilIdx, right: nilIdx, rank: rank}
	if n := len(t.free); n > 0 {
		i := t.free[n-1]
		t.free = t.free[:n-1]
		t.nodes[i] = x
		return i
	}
	t.nodes = append(t.nodes, x)
	return int32(len(t.nodes) - 1)
}

func (t *arenaTree) freeNode(i int32) { t.free = append(t.free, i) }

//line ziptree/ziptree.gw:309
func (t *arenaTree) randomRank() uint8 {
	k := uint8(0)
	for t.rng.Intn(2) == 1 {
		k++
	}
	return k
}

//line ziptree/ziptree.gw:320
func (t *arenaTree) Contains(key int32) bool {
	for x := t.root; x != nilIdx; {
		switch n := t.nodes[x]; {
		case key == n.key:
			return true
		case key < n.key:
			x = n.left
		default:
			x = n.right
		}
	}
	return false
}

//line ziptree/ziptree.gw:340
func (t *arenaTree) insert(x, root int32) int32 {
	if root == nilIdx {
		return x
	}
	if t.nodes[x].key < t.nodes[root].key {
		if t.insert(x, t.nodes[root].left) == x {
			if t.nodes[x].rank < t.nodes[root].rank {
				t.nodes[root].left = x
			} else {
				t.nodes[root].left = t.nodes[x].right
				t.nodes[x].right = root
				return x
			}
		}
	} else {
		if t.insert(x, t.nodes[root].right) == x {
			if t.nodes[x].rank <= t.nodes[root].rank {
				t.nodes[root].right = x
			} else {
				t.nodes[root].right = t.nodes[x].left
				t.nodes[x].left = root
				return x
			}
		}
	}
	return root
}

//line ziptree/ziptree.gw:370
func (t *arenaTree) Insert(key int32) {
	if t.Contains(key) {
		return
	}
	t.root = t.insert(t.alloc(key, t.randomRank()), t.root)
}

//line ziptree/ziptree.gw:379
func (t *arenaTree) zip(x, y int32) int32 {
	if x == nilIdx {
		return y
	}
	if y == nilIdx {
		return x
	}
	if t.nodes[x].rank < t.nodes[y].rank {
		t.nodes[y].left = t.zip(x, t.nodes[y].left)
		return y
	}
	t.nodes[x].right = t.zip(t.nodes[x].right, y)
	return x
}

//line ziptree/ziptree.gw:399
func (t *arenaTree) deleteNode(key, root int32) int32 {
	if key == t.nodes[root].key {
		r := t.zip(t.nodes[root].left, t.nodes[root].right)
		t.freeNode(root)
		return r
	}
	if key < t.nodes[root].key {
		if l := t.nodes[root].left; key == t.nodes[l].key {
			t.nodes[root].left = t.zip(t.nodes[l].left, t.nodes[l].right)
			t.freeNode(l)
		} else {
			t.deleteNode(key, l)
		}
	} else {
		if r := t.nodes[root].right; key == t.nodes[r].key {
			t.nodes[root].right = t.zip(t.nodes[r].left, t.nodes[r].right)
			t.freeNode(r)
		} else {
			t.deleteNode(key, r)
		}
	}
	return root
}

//line ziptree/ziptree.gw:424
func (t *arenaTree) Delete(key int32) {
	if !t.Contains(key) {
		return
	}
	t.root = t.deleteNode(key, t.root)
}

//line ziptree/ziptree.gw:456
type pnode struct {
	key         int
	left, right *pnode
}

type prfTree struct {
	root *pnode
	seed uint64
}

func mix(z uint64) uint64 {
	z += 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func (t *prfTree) rank(key int) int {
	h := mix(uint64(key) ^ t.seed)
	return bits.TrailingZeros64(h | 1<<63) // 0..63
}

//line ziptree/ziptree.gw:483
func (t *prfTree) Contains(key int) bool {
	for x := t.root; x != nil; {
		switch {
		case key == x.key:
			return true
		case key < x.key:
			x = x.left
		default:
			x = x.right
		}
	}
	return false
}

//line ziptree/ziptree.gw:500
func (t *prfTree) insert(x, root *pnode) *pnode {
	if root == nil {
		return x
	}
	if x.key < root.key {
		if t.insert(x, root.left) == x {
			if t.rank(x.key) < t.rank(root.key) {
				root.left = x
			} else {
				root.left = x.right
				x.right = root
				return x
			}
		}
	} else {
		if t.insert(x, root.right) == x {
			if t.rank(x.key) <= t.rank(root.key) {
				root.right = x
			} else {
				root.right = x.left
				x.left = root
				return x
			}
		}
	}
	return root
}

//line ziptree/ziptree.gw:531
func (t *prfTree) Insert(key int) {
	if t.Contains(key) {
		return
	}
	t.root = t.insert(&pnode{key: key}, t.root)
}

//line ziptree/ziptree.gw:541
func (t *prfTree) zip(x, y *pnode) *pnode {
	if x == nil {
		return y
	}
	if y == nil {
		return x
	}
	if t.rank(x.key) < t.rank(y.key) {
		y.left = t.zip(x, y.left)
		return y
	}
	x.right = t.zip(x.right, y)
	return x
}

//line ziptree/ziptree.gw:558
func (t *prfTree) deleteNode(key int, root *pnode) *pnode {
	if key == root.key {
		return t.zip(root.left, root.right)
	}
	if key < root.key {
		if key == root.left.key {
			root.left = t.zip(root.left.left, root.left.right)
		} else {
			t.deleteNode(key, root.left)
		}
	} else {
		if key == root.right.key {
			root.right = t.zip(root.right.left, root.right.right)
		} else {
			t.deleteNode(key, root.right)
		}
	}
	return root
}

//line ziptree/ziptree.gw:579
func (t *prfTree) Delete(key int) {
	if !t.Contains(key) {
		return
	}
	t.root = t.deleteNode(key, t.root)
}
