This change file runs wordcube in parallel. The choices of the top-level start
word (the main-diagonal word) are completely independent of one another, so
handing them out to several goroutines speeds things up by the number of
cores. Give the number of workers (a number) on the command line, and that many
workers take start words one at a time from an atomic work queue, search each
with their own |worker|, and add up their tallies at the end. The load varies a
great deal from one start word to another (words with common first letters are
heavier), so a dynamic queue balances better than a static split. The counts
(83576 / 75130) and the number of nodes are exactly those of the sequential
version. To apply it:

    gtangle wordcube.gw wordcube-par.ch     (-> the parallel wordcube.go)

Exactly three things change: the imports gain the concurrency packages, the
command line supplies the number of workers, and the driver that ran through
the start words in turn is replaced by a pool of goroutines. The remaining
sections---searching, counting, reporting---are the same with one worker or
many.

@x
	"sort"
)
@y
	"runtime"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
)
@z

@x
others. The main program counts with a single worker, one start after
another, but thanks to this bundle the accompanying change file
\.{wordcube-par.ch} can run several in parallel. Globals hold only the word
@y
others. Since each worker carries its own state, several workers can search
side by side without locks. Globals hold only the word
@z

@x
The main program runs through all the start words in turn with a single
worker. When it is done, that worker's tallies are the totals. The search
takes minutes and the answer comes only at the end, so we show signs of life
by reporting on standard error how many start words have been processed---\.{\\r}
keeps overwriting the same line. (The parallel version replaces this one
section with several workers; that story is told in the accompanying change
file.)
@y
The search is completely independent for each top-level start word (the
diagonal word $a_{00\ast}$), so we simply hand the start words out to several
workers. We launch |workers| workers as goroutines, and each takes start words
one at a time from an atomic work queue and searches with its own |worker|.
The load varies a great deal from one start word to another (words with common
first letters are heavier), so letting whichever worker finishes first take
the next one balances better than splitting the work evenly in advance. When
all are done, we add up the workers' tallies.
@z

@x
var wk worker
for w := 0; w < len(words); w++ {
	wk.searchFrom(w)
	fmt.Fprintf(os.Stderr, "\rprogress: start word %d/%d, nodes %d ", w+1, len(words), wk.nodes)
}
fmt.Fprintln(os.Stderr)
count, distinct, nodes, profile = wk.count, wk.distinct, wk.nodes, wk.profile
@y
pool := make([]worker, workers)
var next int64 = -1
var wg sync.WaitGroup
for g := range pool {
	wg.Add(1)
	go func(wk *worker) {
		defer wg.Done()
		for {
			w := int(atomic.AddInt64(&next, 1))
			if w >= len(words) {
				return
			}
			wk.searchFrom(w)
		}
	}(&pool[g])
}
wg.Wait()
for g := range pool {
	count += pool[g].count
	distinct += pool[g].distinct
	nodes += pool[g].nodes
	for t := range profile {
		profile[t] += pool[g].profile[t]
	}
}
@z

@x
@ The word file may be given as a command-line argument; otherwise we use
\.{sgb-words.txt}.

@<Process the command line@>=
wordFile = "sgb-words.txt"
if len(os.Args) >= 2 {
	wordFile = os.Args[1]
}
@y
@ The word file may be given as a command-line argument; otherwise we use
\.{sgb-words.txt}. We also read the number of workers (a number). The file and
the number of workers may be given in either order. Without a number of
workers we launch one per CPU core; give |1| for a sequential run.

@<Process the command line@>=
wordFile = "sgb-words.txt"
workers := runtime.NumCPU()
for _, a := range os.Args[1:] {
	if k, err := strconv.Atoi(a); err == nil {
		workers = k
	} else {
		wordFile = a
	}
}
if workers < 1 {
	workers = 1
}
@z
