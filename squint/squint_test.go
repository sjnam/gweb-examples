//line squint/squint.gw:61
package squint

import (
	"context"
	"fmt"
	"testing"
)

//line squint/squint.gw:858
func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx
}

//line squint/squint.gw:868
func checkTerms(t *testing.T, name string, F PS, want []string) {
	t.Helper()
	for i, w := range want {
		got := F.Get().RatString()
		if got != w {
			t.Fatalf("%s: %d번째 항이 %s인데 %s여야 한다", name, i, got, w)
		}
	}
}

//line squint/squint.gw:886
func printTerms(F PS, n int) {
	for i, c := range F.Take(n) {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(c.RatString())
	}
	fmt.Println()
}

//line squint/squint.gw:385
func TestDeriv(t *testing.T) {
	// ${d\over dx} 1/(1-x) = 1/(1-x)^2 = 1 + 2x + 3x^2 +\ldots$
	checkTerms(t, "deriv(Ones)", Deriv(Ones(newCtx(t))),
		[]string{"1", "2", "3", "4", "5", "6"})
}

//line squint/squint.gw:770
func TestRecip(t *testing.T) {
	// $1/(1/(1-x)) = 1 - x$
	checkTerms(t, "recip(Ones)", Recip(Ones(newCtx(t))),
		[]string{"1", "-1", "0", "0", "0", "0"})
}

//line squint/squint.gw:900
func ExampleExp() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	printTerms(Exp(X(ctx)), 8)
	// Output: 1 1 1/2 1/6 1/24 1/120 1/720 1/5040
	//
//line squint/squint.gw:904
//line squint/squint.gw:905
}

//line squint/squint.gw:913
func ExampleFix() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tan := Fix(ctx, func(T PS) PS {
		TT := Split(T, 2)
		return Integ(rat(0, 1), Add(Series(ctx, rat(1, 1)), Mul(TT[0], TT[1])))
	})
	printTerms(tan, 10)
	// Output: 0 1 0 1/3 0 2/15 0 17/315 0 62/2835
	//
//line squint/squint.gw:921
//line squint/squint.gw:922
}

//line squint/squint.gw:929
func ExampleFix_catalan() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cat := Fix(ctx, func(C PS) PS {
		CC := Split(C, 2)
		return Add(Series(ctx, rat(1, 1)), Xmul(Mul(CC[0], CC[1])))
	})
	printTerms(cat, 10)
	// Output: 1 1 2 5 14 42 132 429 1430 4862
	//
//line squint/squint.gw:937
//line squint/squint.gw:938
}

//line squint/squint.gw:944
func ExampleMsubst() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	atan := Integ(rat(0, 1), Msubst(Ones(ctx), rat(-1, 1), 2))
	printTerms(atan, 10)
	// Output: 0 1 0 -1/3 0 1/5 0 -1/7 0 1/9
	//
//line squint/squint.gw:949
//line squint/squint.gw:950
}

//line squint/squint.gw:957
func ExampleRev() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	atan := Integ(rat(0, 1), Msubst(Ones(ctx), rat(-1, 1), 2))
	printTerms(Rev(atan), 10)
	// Output: 0 1 0 1/3 0 2/15 0 17/315 0 62/2835
	//
//line squint/squint.gw:962
//line squint/squint.gw:963
}
