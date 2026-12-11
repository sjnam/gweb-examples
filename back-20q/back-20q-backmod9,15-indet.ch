% back-20q-backmod9,15-indet.ch
% A GWEB change file for back-20q.gw. It is a port of Knuth's CWEB change
% file of the same name, which he published along with the original.
%
%   gtangle back-20q.gw back-20q-backmod9,15-indet.ch
%   gweave  back-20q.gw back-20q-backmod9,15-indet.ch
%
% On top of the two changes of back-20q-backmod9,15.ch, it takes (D) of
% question 20 ("indeterminate") to be true rather than false.

@x
\opt{A}~$\in[59\dts62]$&\opt{B}~$\in[52\dts55]$&\opt{C}~$\in[44\dts49]$&
 \opt{D}~$\in[59\dts67]$&\opt{E}~$\in[44\dts53]$\cr
@y
\opt{A}~$\in[59\dts62]$&\opt{B}~$\in[52\dts55]$&\opt{C}~$\in[44\dts49]$&
 \opt{D}~$\in[59\dts67]$&\opt{E}~$\in[39\dts43]$\cr
@z
@x
\opt{A}~$\{7\}$&\opt{B}~$\{9\}$&\opt{C}~not $\{11\}$&\opt{D}~$\{13\}$&
 \opt{E}~$\{15\}$\cr
@y
\opt{A}~$\{7\}$&\opt{B}~$\{9\}$&\opt{C}~$\{11\}$&\opt{D}~$\{13\}$&
 \opt{E}~$\{15\}$\cr
@z
@x
@ ``9. The sum of all question numbers whose answers are correct and the same
as this one is: \opt{A}~$\in[59\dts62]$ \opt{B}~$\in[52\dts55]$
\opt{C}~$\in[44\dts49]$ \opt{D}~$\in[59\dts67]$ \opt{E}~$\in[44\dts53]$''
@y
@ ``9. The sum of all question numbers whose answers are correct and the same
as this one is: \opt{A}~$\in[59\dts62]$ \opt{B}~$\in[52\dts55]$
\opt{C}~$\in[44\dts49]$ \opt{D}~$\in[59\dts67]$ \opt{E}~$\in[39\dts43]$''
@z
@x
	q9lo = [5]int{59, 52, 44, 59, 44}
	q9hi = [5]int{62, 55, 49, 67, 53}
@y
	q9lo = [5]int{59, 52, 44, 59, 39}
	q9hi = [5]int{62, 55, 49, 67, 43}
@z
@x
@ ``15. The set of odd-numbered questions with answer A is:
\opt{A}~$\{7\}$ \opt{B}~$\{9\}$ \opt{C}~not $\{11\}$ \opt{D}~$\{13\}$
\opt{E}~$\{15\}$''
@y
@ ``15. The set of odd-numbered questions with answer A is:
\opt{A}~$\{7\}$ \opt{B}~$\{9\}$ \opt{C}~$\{11\}$ \opt{D}~$\{13\}$
\opt{E}~$\{15\}$''
@z
@x
@ If the answer is correct and is \opt{B} or \opt{D}, only the named question
is A, and none of the other odd-numbered questions is A. The odd numbers are
1, 3, 5, 7, 9, 11, 13, 15, 17, 19, but question 15 drops out by itself,
since its answer is B or D.
@<Cases of the big switch@>=
case pack(0, 15, B), pack(0, 15, D):
	i, j = 9, 13
	if x == D {
		i, j = 13, 9
	}
	if !force(i, A) || !denyAll(A, 11, j, 1, 3, 5, 7, 17, 19) {
		goto bad
	}
	goto okay

@ The rest are postponed. But question 3 precedes question 15 in the order,
so if the answer to question 3 is A, we already know that 3 is in the set.
Then the set can't be $\{9\}$, $\{13\}$, or $\{11\}$, so the claim that
\opt{C} is correct, and the claim that \opt{B} or \opt{D} is wrong, become
plausible on the spot.
@<Cases of the big switch@>=
case pack(0, 15, C), pack(1, 15, B), pack(1, 15, D):
	if eq(3, AA) {
		goto okay
	}
	goto postpone
case pack(1, 15, C):
	goto postpone

@ Among the postponed checks, \opt{B} and \opt{D} are a pair. If only the
named question is A and none of the other odd ones is, the claim comes out
true, so we back up.
@<Cases of the postponed switch@>=
case pack(1, 15, B), pack(1, 15, D):
	i = 9
	if x == D {
		i = 13
	}
	holds := true
	for _, r := range [3]int{9, 11, 13} {
		if r == i {
			holds = eq(r, AA)
		} else {
			holds = ne(r, AA)
		}
		if !holds {
			break
		}
	}
	if holds && ne(1, AA) && ne(5, AA) && ne(7, AA) && ne(17, AA) && ne(19, AA) {
		goto b5
	}

@ And then \opt{C}. This is the first place where the original goes wrong.

Option \opt{C} says ``not $\{11\}$,'' so the claim is {\it true\/} when the
set is {\it not\/} $\{11\}$. Hence if the answer must be correct we must back
up when the set is $\{11\}$, and if the answer must be wrong we must back up
when the set is {\it not\/} $\{11\}$. The two conditions are exact
opposites.

But the original lumps the two cases into one branch with one and the same
test, so for 15\opt{C} that must be wrong the verdict comes out inverted. As
a result the published program prints a few answer sheets that insist
question 15 is wrong when it is actually correct. Below, passing |u| to
|clash| separates the two cases.
@<Cases of the postponed switch@>=
case pack(0, 15, C), pack(1, 15, C):
	holds := ne(1, AA) && ne(3, AA) && ne(5, AA) && ne(7, AA) && ne(9, AA) &&
		eq(11, AA) && ne(13, AA) && ne(17, AA) && ne(19, AA)
	if clash(u, !holds) { // the claim is ``the set is not $\{11\}$''
		goto b5
	}
@y
@ If the answer is correct and is \opt{B}, \opt{C}, or \opt{D}, only the
named question is A, and none of the other odd-numbered questions is A. The
odd numbers are 1, 3, 5, 7, 9, 11, 13, 15, 17, 19, but question 15 drops out
by itself, since its answer is B, C, or D.

With the five options lined up, the three cases merge into one branch.
\opt{B} names $9$, \opt{C} names $11$, and \opt{D} names $13$, so the named
question is $9+2(x-\.B)$.
@<Cases of the big switch@>=
case pack(0, 15, B), pack(0, 15, C), pack(0, 15, D):
	k = 9 + 2*(x-B)
	if !force(k, A) {
		goto bad
	}
	for _, r := range [9]int{9, 11, 13, 1, 3, 5, 7, 17, 19} {
		if r != k && !deny(r, A) {
			goto bad
		}
	}
	goto okay

@ The three that must be wrong form one branch too. Question 3 precedes
question 15 in the order, so if the answer to question 3 is A, we already
know that 3 is in the set. Then the set can't be a singleton, and the claim
is false on the spot.
@<Cases of the big switch@>=
case pack(1, 15, B), pack(1, 15, C), pack(1, 15, D):
	if eq(3, AA) {
		goto okay
	}
	goto postpone

@ The postponed check goes the same way. If only the named question is A
and none of the other odd ones is, the claim comes out true, so we back up.
We arrive knowing that question 3 is not A, so there's no need to look at
it.

Notice something here. The spot where the published original went wrong,
15\opt{C}, doesn't arise at all in this version. With \opt{C} saying plain
$\{11\}$ instead of ``not $\{11\}$,'' the five options line up. The mistake
in the original seems to have come from turning just \opt{C} around in this
lined-up shape without fixing the postponed check along with it.
@<Cases of the postponed switch@>=
case pack(1, 15, B), pack(1, 15, C), pack(1, 15, D):
	k = 9 + 2*(x-B)
	holds := true
	for _, r := range [8]int{9, 11, 13, 1, 5, 7, 17, 19} {
		if r == k {
			holds = eq(r, AA)
		} else {
			holds = ne(r, AA)
		}
		if !holds {
			break
		}
	}
	if holds {
		goto b5
	}
@z
@x
the discussion in Knuth's book, \opt{D} is always false. Here \opt{E} is
assumed false too, a hypothesis that must be confirmed by examining the
output of this program. For \opt{A}, \opt{B}, and \opt{C} we read the
@y
the discussion in Knuth's book, \opt{D} is always false, but here, just for
fun, we take \opt{D} to be always {\it true}. And \opt{E} is assumed false,
a hypothesis that must be confirmed by examining the output of this
program. For \opt{A}, \opt{B}, and \opt{C} we read the
@z
@x
case pack(0, 20, D), pack(0, 20, E):
	goto bad
case pack(1, 20, A), pack(1, 20, B), pack(1, 20, C):
	if score != 18+x {
		goto okay
	}
	goto bad
case pack(1, 20, D), pack(1, 20, E):
	goto okay
@y
case pack(1, 20, D), pack(0, 20, E):
	goto bad
case pack(1, 20, A), pack(1, 20, B), pack(1, 20, C):
	if score != 18+x {
		goto okay
	}
	goto bad
case pack(0, 20, D), pack(1, 20, E):
	goto okay
@z
@x
@* Running it.
First let's look for an answer sheet that gets all twenty questions right.
$$\.{\$ back-20q 0 0}$$
There are no solutions. What about nineteen, then? If we name each question
in turn as the one to get wrong and run twenty times, solutions come out in
only two cases: one sheet when question 19 is wrong, and two when question 20
is wrong. So the maximum score on this test is {\it 19}.

Of those three sheets, exactly one gets question 20 right as well.
$$\mplibcode
sheet := "DCEABEBCEABEAEDBDABB"; wrongq := 19; beginfig(3);
@y
@* Running it.
This is the variant with questions 9 and 15 touched up and, on top of that,
\opt{D} of question 20 taken to be true. First let's look for an answer
sheet that gets all twenty questions right.
$$\.{\$ back-20q 0 0}$$
Here too there are no solutions. Going down to nineteen, two sheets come
out: one when question 19 is wrong, and one when question 20 is wrong. So
the maximum score is still {\it 19}.

Of the two, this is the one that gets question 20 right.
$$\mplibcode
sheet := "DCEABEDCEAEBAEDBDADD"; wrongq := 19; beginfig(3);
@z
@x
\figcap{{\it Figure\/} 3: The one and only answer sheet
\.{DCEABEBCEABEAEDBDABB} found by \.{back-20q 19 0}. Answer B to question 20
says ``the maximum score is 19,'' and this sheet does score 19---it all
hangs together.}

The other two sheets get question 20 wrong, so each says of itself ``this
sheet doesn't score 19'' while scoring 19. That too is within the rules.

@ If we go through all the cases with only eighteen right (there are 190 ways
to choose the questions to get wrong), the sheets multiply. Running all 211
patterns the command line can choose gives 701 answer sheets in all: 3 of
them score 19, and the other 698 score 18.

@ Let's settle the two places pointed out earlier with numbers. Compiling
the published \.{CWEB} version as is and running the same 211 patterns gives
692 sheets. Compared with the fixed version:
\smallskip
\itemitem{$\bullet$} 5 sheets appear only in the published version. All of
them have a lowercase \.c as the answer to question 15, but checking the
claim of question 15 directly shows it is {\it true}. They insist it's
wrong, so they don't qualify as answer sheets.
\itemitem{$\bullet$} 14 sheets are missed by the published version. All of
them have a lowercase answer to question 18. Because of the unreachable line
we saw, every road with question 18 wrong was blocked.
\smallskip\noindent
Fortunately neither mistake touches the conclusion of the puzzle. There is
still no 20-point sheet, and the 19-point sheets are still just those three.
All the differences are among the 18-point sheets.
@y
\figcap{{\it Figure\/} 3: The answer sheet \.{DCEABEDCEAEBAEDBDADD} found
by \.{back-20q 19 0}. Answer D to question 20 says ``indeterminate,'' which
this variant takes to be true, so it all hangs together. It's fun to compare
it with the sheet that held the same place in the original version.}

@ Running all 211 patterns the command line can choose gives 139 answer
sheets in all: 2 of them score 19, and the other 137 score 18. Merely
opening up \opt{D} of question 20 as true raised 63 sheets to 139.
@z
@x
First, I compared it on all 211 patterns with the \.{CWEB} original with the
two places above fixed. Neither the answer sheets nor the number of nodes in
the search tree differed by a single digit. The mem counts did differ, by
$1$ and $3$ in two cases, because in the postponed check of question 19 the
original uses a bitwise and instead of a logical and, which doesn't
short-circuit.
@y
First, I applied the same change file to the \.{CWEB} original with the
unreachable line of question 18 fixed, and compared on all 211 patterns.
Neither the answer sheets nor the number of nodes in the search tree
differed by a single digit. The mem counts differed by $1$ or $2$ in five
cases, because in the postponed check of question 19 the original uses a
bitwise and instead of a logical and, which doesn't short-circuit.
@z
@x
Second, I wrote a separate grader that shares nothing with this program and
regraded the 701 sheets one by one, straight from the statements of the
twenty questions. An answer written in uppercase must make a true claim, one
in lowercase a false claim. All 701 passed.
@y
Second, I wrote a separate grader that shares nothing with this program and
regraded the 139 sheets one by one, straight from the statements of the
twenty questions. An answer written in uppercase must make a true claim, one
in lowercase a false claim. All 139 passed.
@z
