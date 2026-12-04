//line perm/perm.gw:25
package perm

import (
	"math/rand"
	"time"
)

//line perm/perm.gw:51
type PermutationGenerator struct {
	rng *rand.Rand
}

func NewPermutationGenerator(seed int64) *PermutationGenerator {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return &PermutationGenerator{
		rng: rand.New(rand.NewSource(seed)),
	}
}

//line perm/perm.gw:66
func NewDefaultGenerator() *PermutationGenerator {
	return NewPermutationGenerator(0)
}

//line perm/perm.gw:107
func (pg *PermutationGenerator) Generate(n, m int) []int {
	if m <= 0 || n <= 0 || m > n {
		return nil
	}

	result := make([]int, 0, m)
	selected := make(map[int]bool, m)

//line perm/perm.gw:120
	for j := n - m + 1; j <= n; j++ {
		t := pg.rng.Intn(j) + 1
		if selected[t] {
			result = append(result, j)
			selected[j] = true
		} else {
			result = append(result, t)
			selected[t] = true
		}
	}

//line perm/perm.gw:115
	return result
}

//line perm/perm.gw:134
func (pg *PermutationGenerator) GenerateChannel(n, m int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		perm := pg.Generate(n, m)
		for _, val := range perm {
			ch <- val
		}
	}()
	return ch
}

//line perm/perm.gw:148
var defaultGenerator = NewDefaultGenerator()

//line perm/perm.gw:152
func Generate(n, m int) []int {
	return defaultGenerator.Generate(n, m)
}

func GenerateChannel(n, m int) <-chan int {
	return defaultGenerator.GenerateChannel(n, m)
}
