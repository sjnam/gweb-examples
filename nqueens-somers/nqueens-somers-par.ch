This change file splits Somers's N queens count over several goroutines. Once
the queens of the first two rows of the search tree are fixed, what lies below
is an independent subtree, so those pairs are laid out as tasks and worker
goroutines take them one at a time through an atomic counter. The critical
loop is not changed by a single character: the worker has local variables of
the same names, and that section is spliced in as it is. Printing the boards
(-p) is dropped. To apply it:

    gtangle nqueens-somers.gw nqueens-somers-par.ch   (-> the parallel nqueens-somers.go)
    ./nqueens-somers 18 [workers]                   (number of cores if workers is omitted)

On this machine (10 cores: 8 performance, 2 efficiency) N=18 drops from 186 to
27 seconds, about 7 times faster. The number of solutions is the same as in
the sequential version.

@x
except that printing the boards is a command-line option. In the original one
had to uncomment a line of the source.
@y
except that this parallel version cannot print the boards; instead, several
worker goroutines share the search.
@z

@x
	"os"
	"strconv"
	"time"
@y
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
@z

@x
	var printBoards bool   // print the solutions as boards?
@y
	var workers int        // the number of worker goroutines
@z

@x
@ The command line gives a single board size $N$. Putting \.{-p} before it
prints the solutions as boards. Somers released the board-printing version
separately as an executable called \.{nqprint}; here the two are merged into
one option.

When the arguments are wrong, the original prints a notice and exits with
status $0$. I left it that way. The size is read with |atoi|, so an argument
that is not a number becomes $0$ and fails the range check. The function
|strconv.Atoi| also returns $0$ when it fails, so the same thing happens.

@<Read the command line@>=
args := os.Args[1:]
if len(args) > 0 && args[0] == "-p" {
	printBoards, args = true, args[1:]
}
if len(args) != 1 {
	@<Print the first two lines of the header@>
	fmt.Fprintf(out, "This program calculates the total number of solutions "+
		"to the N Queens problem.\n")
	fmt.Fprintf(out, "Usage: nq [-p] <width of board>\n")
	out.Flush()
	return
}
n, _ = strconv.Atoi(args[0])
if n < minBoard || n > maxBoard {
	fmt.Fprintf(out, "Width of board must be between %d and %d, inclusive.\n",
		minBoard, maxBoard)
	out.Flush()
	return
}

@y
@ The command line gives the board size $N$, optionally followed by the number
of worker goroutines. Without it, |runtime.NumCPU()| workers are launched, that
is, one per logical core of the machine. If it is not a number or is less than
$1$, one worker is used. There is no \.{-p} option for printing boards. With
several workers printing at once the boards would be jumbled, and the solutions
could not be numbered as in the original.

When the arguments are wrong, the original prints a notice and exits with
status $0$. I left it that way. The size is read with |atoi|, so an argument
that is not a number becomes $0$ and fails the range check. The function
|strconv.Atoi| also returns $0$ when it fails, so the same thing happens.

@<Read the command line@>=
args := os.Args[1:]
if len(args) < 1 || len(args) > 2 {
	@<Print the first two lines of the header@>
	fmt.Fprintf(out, "This program calculates the total number of solutions "+
		"to the N Queens problem.\n")
	fmt.Fprintf(out, "Usage: nq <width of board> [workers]\n")
	out.Flush()
	return
}
n, _ = strconv.Atoi(args[0])
if n < minBoard || n > maxBoard {
	fmt.Fprintf(out, "Width of board must be between %d and %d, inclusive.\n",
		minBoard, maxBoard)
	out.Flush()
	return
}
workers = runtime.NumCPU()
if len(args) == 2 {
	workers, _ = strconv.Atoi(args[1])
}
if workers < 1 {
	workers = 1
}

@z

@x
@<One solution found@>=
if printBoards {
	@<Print the solution and its mirror image@>
}
numsolutions++
@y
@<One solution found@>=
numsolutions++
@z

@x
	numsolutions = 1 // the one board where the mirror argument fails
	if printBoards {
		fmt.Fprintf(out, "*** Solution #: 1 ***\nQ \n\n")
	}
@y
	numsolutions = 1 // the one board where the mirror argument fails
@z

@x
@ This is the original's function |Nqueen|. It is called from one place only,
so it is a named section.

The array names shorten the original's Hungarian names: |queen| is
|aQueenBitRes|, |cols| is |aQueenBitCol|, |negd| is |aQueenBitNegDiag|, |posd|
is |aQueenBitPosDiag|, and |stack| is |aStack|. The stack needs one slot for
the sentinel and one per row, but following the original it has two to spare.
The |^uint64(0)| stored in the sentinel slot is the number with all bits 1.
Here |^| is the unary operator that flips every bit, though in this document's
code it prints as the same symbol as exclusive or.

@<Count half by Somers's method and double@>=
var (
	queen, cols, negd, posd [maxBoard]uint64 // for each row
	stack   [maxBoard + 2]uint64            // for each row, the squares not yet tried
	sp      int                              // the top of the stack
	numrows int                              // the current row
	lsb     uint64                           // the lowest 1-bit
	bitfield uint64                          // the squares to try in the current row
)
odd := n & 1                // 1 if the board's width is odd
boardMinus := n - 1         // the number of the last row
mask := uint64(1)<<n - 1    // $N$ ones
stack[0] = ^uint64(0)       // the sentinel
for i := 0; i < 1+odd; i++ {
	if i == 0 {
		@<Open the lower half of the first row@>
	} else {
		@<Put a queen in the middle of the first row, and open the lower half of the second row@>
	}
	@<The critical loop@>
}
numsolutions *= 2 // count the mirror images

@y
@ This is the original's function |Nqueen|. In the parallel version, this
section divides up the work.

Once the queens of the first two rows of the search tree are fixed, what lies
below is a subtree that shares nothing with the other branches. So we first
lay out every pair of queens for the first two rows as a list of tasks
|tasks|, and |workers| workers take them one at a time and count. Splitting by
the first row alone would be uneven. For $N=16$ there are only eight
candidates for the first row after symmetry, and the subtrees of the edge
squares are much smaller than those of the middle squares, so the workers that
finish first sit idle. Splitting by two rows gives a hundred-odd tasks, which
spread evenly. The second pass on odd boards splits the same way, into ``the
middle square and one square of the second row.''

The task list is built by following exactly how the original's two passes
start. So the two sections that began the two passes in the sequential
version become the sections that build the tasks here.

@<Count half by Somers's method and double@>=
type task struct{ q0, q1 uint64 } // the queens of the first and second rows
var tasks []task
odd := n & 1                // 1 if the board's width is odd
boardMinus := n - 1         // the number of the last row
mask := uint64(1)<<n - 1    // $N$ ones
for i := 0; i < 1+odd; i++ {
	if i == 0 {
		@<Open the lower half of the first row@>
	} else {
		@<Put a queen in the middle of the first row, and open the lower half of the second row@>
	}
}
@<Launch the workers and count the tasks among them@>
numsolutions *= 2 // count the mirror images

@ Each worker carries the whole state of the original separately: four
arrays and the stack, the top of the stack, the current row, two bit strings,
and the count of solutions. The names are exactly those of the sequential
version, so |@<The critical loop@>| can be spliced into the worker without
changing a single character.

The array names shorten the original's Hungarian names: |queen| is
|aQueenBitRes|, |cols| is |aQueenBitCol|, |negd| is |aQueenBitNegDiag|, |posd|
is |aQueenBitPosDiag|, and |stack| is |aStack|. The |^uint64(0)| stored in the
sentinel slot is the number with all bits 1. Here |^| is the unary operator
that flips every bit, though in this document's code it prints as the same
symbol as exclusive or.

The worker's count |numsolutions| has the same name as the global variable and
shadows it. Precisely because of that, the |numsolutions++| of
|@<One solution found@>| increments the worker's own count. When all are done,
the workers' counts are added to the global count. Incrementing a shared
variable atomically for every solution would make several cores fight over a
single cache line and slow things down.

A worker takes its next task by atomically incrementing the shared counter
|next|. Whichever worker finishes first takes the next one, so the load stays
balanced even though the tasks vary in size. The goroutines are launched with
|Go| of |sync.WaitGroup|, and we wait for all of them to finish.

@<Launch the workers and count the tasks among them@>=
var wg sync.WaitGroup
var next int64 = -1 // the last task handed out
counts := make([]uint64, workers)
for w := range counts {
	wg.Go(func() {
		var (
			queen, cols, negd, posd [maxBoard]uint64 // for each row
			stack        [maxBoard + 2]uint64       // for each row, the squares not yet tried
			sp, numrows  int                         // the top of the stack, the current row
			lsb, bitfield uint64                     // the lowest 1-bit, the squares to try
			numsolutions uint64                      // this worker's count
		)
		stack[0] = ^uint64(0) // the sentinel
		for {
			k := int(atomic.AddInt64(&next, 1))
			if k >= len(tasks) {
				break
			}
			@<Take task |tasks[k]| and start at the third row@>
			@<The critical loop@>
		}
		counts[w] = numsolutions
	})
}
wg.Wait()
for _, c := range counts {
	numsolutions += c
}

@ A task is a state in which the queens |t.q0| and |t.q1| of the first two
rows are fixed. The three threat bit strings of the third row follow directly
from those two. Written in one step, without going through the bit strings of
the second row, they are as below.

On the stack, two $0$s are pushed above the sentinel. They mean that the first
two rows have no more squares to try in this task. Then, when the third row
has been tried out, the loop climbs up popping the two $0$s, stops when it
hits the sentinel, and the worker moves on to the next task. This is the
trick the original used in the second pass on odd boards, widened by one row.

It also works correctly for $N=3$, where the third row is the last row. For
$N=2$ there is no way to place two non-attacking queens in the first two rows,
so no tasks are created at all.

@<Take task |tasks[k]| and start at the third row@>=
t := tasks[k]
cols[2] = t.q0 | t.q1
negd[2] = (t.q0>>1 | t.q1) >> 1
posd[2] = (t.q0<<1 | t.q1) << 1
stack[1], stack[2], sp = 0, 0, 3
numrows = 2
bitfield = mask &^ (cols[2] | negd[2] | posd[2])

@z

@x
@ The first pass is an ordinary search, except that the first row opens only
bits $0$ through $\lfloor N/2\rfloor-1$. On an odd board the middle bit
$\lfloor N/2\rfloor$ is left out. For example, for $N=5$ |bitfield| is
\.{00011}, and for $N=7$ it is \.{0000111}.

Do not read the expression |1<<half - 1| with \CEE/ eyes. In \GO/, shifts bind
tighter than subtraction, so this is $2^{\hbox{\sevenit half\/}}-1$. In \CEE/,
on the contrary, subtraction binds first, and the same expression would be
$2^{\hbox{\sevenit half\/}-1}$. That is why the original puts parentheses in
\.{(1 << half) - 1}. The same goes for |mask| in the previous section.

@<Open the lower half of the first row@>=
half := n >> 1
bitfield = 1<<half - 1
sp = 1
queen[0] = 0
cols[0], posd[0], negd[0] = 0, 0, 0

@y
@ The tasks of the first pass. Pick the first row's queen |q0| one at a time
from the half with lower bit numbers, and make a task for each square of the
second row not blocked by that queen. The second row's threats are |q0| itself
and |q0| shifted one square each way. Extracting and turning off the lowest bit
is done with |-f & f| and |&^=|, as in the critical loop.

Do not read the expression |uint64(1)<<(n>>1) - 1| with \CEE/ eyes. In \GO/,
shifts bind tighter than subtraction, so this is $2^{\lfloor N/2\rfloor}-1$.
In \CEE/, on the contrary, subtraction binds first. That is why the original
puts parentheses in \.{(1 << half) - 1}.

@<Open the lower half of the first row@>=
for f := uint64(1)<<(n>>1) - 1; f != 0; f &^= -f & f {
	q0 := -f & f
	for bf := mask &^ (q0 | q0>>1 | q0<<1); bf != 0; bf &^= -bf & bf {
		tasks = append(tasks, task{q0, -bf & bf})
	}
}

@z

@x
@ The second pass is made only on odd boards. The first row has only the
middle square, so we start with a queen placed there. The three threat bit
strings of the second row follow directly from that queen. The first row has
no more squares to try, so $0$ is pushed onto the stack.

The second row's bit string is |(bitfield-1)>>1|. Subtracting $1$ from a
number with only the middle bit set turns every bit below it into 1. For
example, for $N=7$, \.{0001000} becomes \.{0000111}. Shifting that one square
right gives \.{0000011}. The square right next to the middle is blocked by a
diagonal anyway, so it is left out from the start.

@<Put a queen in the middle of the first row, and open the lower half of the second row@>=
bitfield = 1 << (n >> 1)
numrows = 1
queen[0] = bitfield
cols[0], posd[0], negd[0] = 0, 0, 0
cols[1] = bitfield
negd[1] = bitfield >> 1
posd[1] = bitfield << 1
sp = 1
stack[sp] = 0; sp++ // the first row has only this one square
bitfield = (bitfield - 1) >> 1

@y
@ The tasks of the second pass, made only on odd boards. The first row's queen
is in the middle square, and the second row opens, as in the original, only
the squares of |(q0-1)>>1|. Subtracting $1$ from a number with only the middle
bit set turns every bit below it into 1, and shifting that one square right
leaves out the square right next to the middle. That square is blocked by a
diagonal anyway.

@<Put a queen in the middle of the first row, and open the lower half of the second row@>=
q0 := uint64(1) << (n >> 1)
for bf := (q0 - 1) >> 1; bf != 0; bf &^= -bf & bf {
	tasks = append(tasks, task{q0, -bf & bf})
}

@z

@x
@* Printing the boards.
With the option \.{-p}, a board is printed for each solution found. This is
the original's function |printtable|. We find only one of each pair, so we
print the solution found together with its mirror image. The solution numbers
advance by two for each pair.

The queen |queen[i]| of row |i| is already a single 1-bit. The original
extracts the lowest bit from it again, which is unnecessary, so I dropped it.
The left square of the board is bit~$0$. The mirror image is obtained by
printing bit $N-1-j$ in square $j$.

@<Print the solution and its mirror image@>=
for k := 0; k < 2; k++ {
	fmt.Fprintf(out, "*** Solution #: %d ***\n", 2*(numsolutions+1)+uint64(k)-1)
	for i := 0; i < n; i++ {
		row := queen[i]
		for j := 0; j < n; j++ {
			if k == 0 && (row>>j)&1 != 0 || k == 1 && row&(1<<(n-j-1)) != 0 {
				fmt.Fprintf(out, "Q ")
			} else {
				fmt.Fprintf(out, ". ")
			}
		}
		fmt.Fprintf(out, "\n")
	}
	fmt.Fprintf(out, "\n")
}

@y
@* Printing the boards.
The parallel version does not print boards. To see them, give \.{-p} to the
sequential version, built without this change file.

@z

@x
kept Somers's stack, since what this document sets out to explain is his
technique.
@y
kept Somers's stack, since what this document sets out to explain is his
technique.

@ On this machine's ten cores (eight performance cores, two efficiency cores)
the parallel version speeds things up this much. Times are in seconds.
$$\vbox{\halign{\hfil$#$\quad&\hfil#\quad&\hfil#\quad&\hfil#\cr
N&\rm sequential&\rm parallel ($10$ workers)&\rm speedup\cr
\noalign{\smallskip}
16&3.576&0.484&7.4\cr
17&25.04&3.402&7.4\cr
18&185.7&26.72&6.9\cr}}$$
Varying the number of workers for $N=17$ gives this.
$$\vbox{\halign{\hfil#\quad&&\hfil#\quad\cr
\rm workers&1&2&4&6&8&10\cr
\rm time&27.89&14.32&7.320&4.947&3.829&3.393\cr}}$$
\noindent Up to eight workers it scales almost linearly: eight workers are
$7.3$ times as fast as one. Adding two more only reaches $8.2$ times, because
those two are efficiency cores.

With a single worker it runs about $10$ percent slower than the sequential
version, and I have not found out why. Fixing the first two rows in advance
actually visits slightly fewer nodes. I tried replacing the outer variables
|mask| and |boardMinus| that the workers use with copies inside the worker,
and confirmed that the workers' arrays stay on the stack instead of escaping
to the heap, but neither was the cause.
@z

@x
\item{$\bullet$} Printing the boards is the option \.{-p}. In the original one
had to uncomment a line of the source and recompile.
@y
\item{$\bullet$} There is no board printing; the sequential version has it as
the option \.{-p}. Instead, the search is split by the first two rows and
handed to several goroutines.
@z

@x
\.{[-p]} is added to the usage line, and the two numbers of the accepted range
differ.
\smallskip
@y
\.{[workers]} is added to the usage line, and the two numbers of the accepted
range differ.
\item{$\bullet$} The parallel version. All $64$ runs of $N=1$ through $16$
with $1$, $2$, $3$, and $10$ workers are correct, and up to $N=12$ they were
also run with the race detector (\.{-race}). $N=17$ and $18$ are correct too.
\smallskip
@z
