% back-20q-backmod9,15-indet.ch
% back-20q.gw 에 대한 GWEB 변경 파일. 커누스가 원본에 딸려 내놓은
% 같은 이름의 CWEB 변경 파일을 옮긴 것이다.
%
%   gtangle back-20q.gw back-20q-backmod9,15-indet.ch
%   gweave  back-20q.gw back-20q-backmod9,15-indet.ch
%
% 위의 두 가지에 더해, 20번의 (D)("정해지지 않는다")를 거짓이 아니라
% 참이라고 놓는다.

@x
\opt{A}~$\in[59\dts62]$&\opt{B}~$\in[52\dts55]$&\opt{C}~$\in[44\dts49]$&
 \opt{D}~$\in[59\dts67]$&\opt{E}~$\in[44\dts53]$\cr
@y
\opt{A}~$\in[59\dts62]$&\opt{B}~$\in[52\dts55]$&\opt{C}~$\in[44\dts49]$&
 \opt{D}~$\in[59\dts67]$&\opt{E}~$\in[39\dts43]$\cr
@z
@x
\opt{A}~$\{7\}$&\opt{B}~$\{9\}$&\opt{C}~$\{11\}$이 아니다&\opt{D}~$\{13\}$&
 \opt{E}~$\{15\}$\cr
@y
\opt{A}~$\{7\}$&\opt{B}~$\{9\}$&\opt{C}~$\{11\}$&\opt{D}~$\{13\}$&
 \opt{E}~$\{15\}$\cr
@z
@x
@ ``9. 답이 맞았으면서 이 문제와 답이 같은 문제들의 번호를 모두 더하면:
\opt{A}~$\in[59\dts62]$ \opt{B}~$\in[52\dts55]$ \opt{C}~$\in[44\dts49]$
\opt{D}~$\in[59\dts67]$ \opt{E}~$\in[44\dts53]$''
@y
@ ``9. 답이 맞았으면서 이 문제와 답이 같은 문제들의 번호를 모두 더하면:
\opt{A}~$\in[59\dts62]$ \opt{B}~$\in[52\dts55]$ \opt{C}~$\in[44\dts49]$
\opt{D}~$\in[59\dts67]$ \opt{E}~$\in[39\dts43]$''
@z
@x
	q9lo = [5]int{59, 52, 44, 59, 44}
	q9hi = [5]int{62, 55, 49, 67, 53}
@y
	q9lo = [5]int{59, 52, 44, 59, 39}
	q9hi = [5]int{62, 55, 49, 67, 43}
@z
@x
@ ``15. 답이 A인 홀수 번호 문제들의 집합은:
\opt{A}~$\{7\}$ \opt{B}~$\{9\}$ \opt{C}~$\{11\}$이 아니다 \opt{D}~$\{13\}$
\opt{E}~$\{15\}$''
@y
@ ``15. 답이 A인 홀수 번호 문제들의 집합은:
\opt{A}~$\{7\}$ \opt{B}~$\{9\}$ \opt{C}~$\{11\}$ \opt{D}~$\{13\}$
\opt{E}~$\{15\}$''
@z
@x
@ 답이 맞으면서 \opt{B}나 \opt{D}라면 지목한 하나만 A이고 나머지 홀수 번호는
모두 A가 아니어야 한다. 홀수 번호는 1, 3, 5, 7, 9, 11, 13, 15, 17, 19인데
15번은 답이 B나 D이니 저절로 빠진다.
@<큰 스위치의 갈래들@>=
case pack(0, 15, B), pack(0, 15, D):
	i, j = 9, 13
	if x == D {
		i, j = 13, 9
	}
	if !force(i, A) || !denyAll(A, 11, j, 1, 3, 5, 7, 17, 19) {
		goto bad
	}
	goto okay

@ 나머지는 미룬다. 다만 차례상 3번이 15번보다 먼저이므로, 3번의 답이 A라면
집합에 3이 들어 있다는 것을 이미 안다. 그러면 집합이 $\{9\}$나 $\{13\}$이나
$\{11\}$일 수 없으니 \opt{C}가 맞다는 주장도, \opt{B}나 \opt{D}가 틀렸다는
주장도 그 자리에서 그럴듯해진다.
@<큰 스위치의 갈래들@>=
case pack(0, 15, C), pack(1, 15, B), pack(1, 15, D):
	if eq(3, AA) {
		goto okay
	}
	goto postpone
case pack(1, 15, C):
	goto postpone

@ 미룬 확인 가운데 \opt{B}와 \opt{D}는 짝이다. 지목한 것 하나만 A이고 나머지
홀수가 모두 A가 아니면 주장이 참이 되어 버리므로 물러선다.
@<미룬 스위치의 갈래들@>=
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

@ 그리고 \opt{C}. 여기가 원문에서 어긋난 첫 자리다.

보기 \opt{C}는 ``$\{11\}$이 아니다''이므로, 이 주장이 {\it 참\/}인 것은 집합이
$\{11\}$이 {\it 아닐\/} 때다. 그러니 답이 맞아야 한다면 집합이 $\{11\}$일 때
물러서야 하고, 답이 틀려야 한다면 집합이 $\{11\}$이 {\it 아닐\/} 때 물러서야
한다. 두 경우의 조건이 서로 정반대다.

그런데 원문은 두 경우를 한 갈래에 묶고 똑같은 검사를 붙여 두었다. 그래서 답이
틀려야 하는 15\opt{C}에 대해 판단이 뒤집힌 채로 나온다. 그 탓에 공개된
프로그램은 15번이 실제로는 맞았는데도 틀렸다고 우기는 답안지를 몇 장 찍어
낸다. 아래에서는 |clash|에 |u|를 넘겨 두 경우를 갈라 준다.
@<미룬 스위치의 갈래들@>=
case pack(0, 15, C), pack(1, 15, C):
	holds := ne(1, AA) && ne(3, AA) && ne(5, AA) && ne(7, AA) && ne(9, AA) &&
		eq(11, AA) && ne(13, AA) && ne(17, AA) && ne(19, AA)
	if clash(u, !holds) { // 주장은 ``집합이 $\{11\}$이 아니다''
		goto b5
	}
@y
@ 답이 맞으면서 \opt{B}나 \opt{C}나 \opt{D}라면 지목한 하나만 A이고 나머지
홀수 번호는 모두 A가 아니어야 한다. 홀수 번호는 1, 3, 5, 7, 9, 11, 13, 15,
17, 19인데 15번은 답이 B나 C나 D이니 저절로 빠진다.

보기 다섯이 나란해지니 세 경우가 한 갈래로 묶인다. \opt{B}는 $9$, \opt{C}는
$11$, \opt{D}는 $13$이므로 지목한 번호는 $9+2(x-\.B)$다.
@<큰 스위치의 갈래들@>=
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

@ 답이 틀려야 하는 셋도 한 갈래다. 차례상 3번이 15번보다 먼저이므로, 3번의
답이 A라면 집합에 3이 들어 있다는 것을 이미 안다. 그러면 집합이 한원소일 수
없으니 주장은 그 자리에서 거짓이 된다.
@<큰 스위치의 갈래들@>=
case pack(1, 15, B), pack(1, 15, C), pack(1, 15, D):
	if eq(3, AA) {
		goto okay
	}
	goto postpone

@ 미룬 확인도 마찬가지다. 지목한 것 하나만 A이고 나머지 홀수가 모두 A가
아니면 주장이 참이 되어 버리므로 물러선다. 3번은 이미 A가 아님을 알고 왔으니
볼 것도 없다.

여기서 눈여겨볼 것이 있다. 공개된 원문이 어긋났던 15\opt{C} 자리가 이 판에는
아예 생기지 않는다. \opt{C}가 ``$\{11\}$이 아니다''가 아니라 그냥 $\{11\}$이
되면서 다섯 보기가 나란해졌기 때문이다. 원문의 오류는 바로 이 나란한 모양에서
\opt{C} 하나만 뒤집어 놓으면서 미룬 확인을 함께 고치지 않아 생긴 것으로 보인다.
@<미룬 스위치의 갈래들@>=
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
문제는 따로 손을 봐 주어야 한다. 커누스의 책에 나오는 논의에 따르면 \opt{D}는
언제나 거짓이다. 여기서는 \opt{E}도 거짓이라고 놓는데, 그 가정은 이 프로그램의
출력을 살펴 확인해야 한다. \opt{A}, \opt{B}, \opt{C}에 대해서는 문제를 살짝
고쳐 읽는다---``최고 점수''가 아니라 ``이번 판이 내놓는 모든 답안지의 점수''로.
그러면 |score|와 견주는 일이 된다.
@y
문제는 따로 손을 봐 주어야 한다. 여기서는 재미 삼아 \opt{D}가 언제나
{\it 참\/}이라고 놓아 본다. 그리고 \opt{E}는 거짓이라고 놓는데, 그 가정은 이
프로그램의 출력을 살펴 확인해야 한다. \opt{A}, \opt{B}, \opt{C}에 대해서는
문제를 살짝
고쳐 읽는다---``최고 점수''가 아니라 ``이번 판이 내놓는 모든 답안지의 점수''로.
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
@* 돌려 보기.
먼저 스무 문제를 모두 맞히는 답안지를 찾아보자.
$$\.{\$ back-20q 0 0}$$
답이 하나도 없다. 그렇다면 열아홉 개까지는 어떨까? 틀릴 문제를 하나씩 지정해
스무 번 돌려 보면, 답이 나오는 것은 두 경우뿐이다. 19번을 틀렸을 때 한 장,
20번을 틀렸을 때 두 장. 그러니 이 시험의 최고 점수는 {\it 19점\/}이다.

그 세 장 가운데 20번까지 맞힌 것은 딱 한 장이다.
$$\mplibcode
sheet := "DCEABEBCEABEAEDBDABB"; wrongq := 19; beginfig(3);
  numeric R, W, V, X; R := 4.6bp; W := 15bp; V := 17bp; X := 128bp;
  for t=1 upto 20:
    numeric col, row, bx, by;
    col := if t <= 10: 0 else: 1 fi;
    row := if t <= 10: t-1 else: t-11 fi;
    bx := col*X;  by := -row*V;
    draw thelabel.lft(dg[t], (bx-7bp, by));
    for c=0 upto 4:
      draw fullcircle scaled 2R shifted (bx + c*W, by);
      if (substring (t-1,t) of sheet) = (substring (c,c+1) of "ABCDE"):
        fill fullcircle scaled (2R-1.6bp) shifted (bx + c*W, by);
      fi
    endfor
    if t = wrongq:
      draw (bx-36bp, by+4bp) -- (bx-28bp, by-4bp);
      draw (bx-36bp, by-4bp) -- (bx-28bp, by+4bp);
    fi
  endfor
  for c=0 upto 4:
    draw thelabel(al[c], (c*W, V-5bp));
    draw thelabel(al[c], (X + c*W, V-5bp));
  endfor
  label.bot(btex $\times$ 가 붙은 하나만 틀렸다---$19$점 etex,
    (.5X+2W, -9*V - 14bp));
endfig;
\endmplibcode$$
\figcap{{\it 그림\/} 3: \.{back-20q 19 0}이 찾아낸 단 하나의 답안지
\.{DCEABEBCEABEAEDBDABB}. 20번의 답 B는 ``최고 점수는 19''라는 뜻이고,
실제로 이 답안지의 점수가 19다---앞뒤가 맞는다.}

나머지 두 장은 20번을 틀린 것이니, 스스로 ``이 답안지는 19점이 아니다''라고
말하면서 19점을 받은 셈이다. 그것도 규칙에는 어긋나지 않는다.

@ 열여덟 개만 맞히는 경우까지 다 훑으면(틀릴 문제를 고르는 방법이 190가지)
답안지가 부쩍 늘어난다. 명령줄이 고를 수 있는 211가지 무늬를 모두 돌리면
답안지가 모두 701장 나온다. 그 가운데 19점짜리가 3장, 나머지 698장은 18점짜리다.

@ 앞에서 짚은 두 자리를 여기서 셈으로 마무리하자. 공개된 \.{CWEB} 판을 그대로
컴파일해 같은 211가지를 돌리면 692장이 나온다. 고친 판과 견주면 이렇다.
\smallskip
\itemitem{$\bullet$} 공개된 판에만 있는 답안지가 5장. 모두 15번의 답이 소문자
\.c인 것들인데, 15번의 주장을 직접 따져 보면 {\it 참\/}이다. 틀렸다고 우기고
있으니 답안지로서 자격이 없다.
\itemitem{$\bullet$} 공개된 판이 놓친 답안지가 14장. 모두 18번의 답이 소문자인
것들이다. 앞서 본 닿지 못하는 줄 때문에 18번이 틀린 길은 아예 막혀 있었다.
\smallskip\noindent
다행히 두 오류 모두 이 퍼즐의 결론은 건드리지 않는다. 20점짜리는 여전히 없고,
19점짜리는 여전히 그 세 장뿐이다. 어긋남은 모두 18점짜리 쪽에서 일어난다.
@y
@* 돌려 보기.
이것은 9번과 15번을 손보고, 거기에 20번의 \opt{D}를 참으로 놓은 변종이다.
먼저 스무 문제를 모두 맞히는 답안지를 찾아보자.
$$\.{\$ back-20q 0 0}$$
여기서도 답이 하나도 없다. 열아홉 개까지 내려가면 두 장이 나온다. 19번을
틀렸을 때 한 장, 20번을 틀렸을 때 한 장. 그러니 최고 점수는 여전히
{\it 19점\/}이다.

두 장 가운데 20번까지 맞힌 것은 이쪽이다.
$$\mplibcode
sheet := "DCEABEDCEAEBAEDBDADD"; wrongq := 19; beginfig(3);
  numeric R, W, V, X; R := 4.6bp; W := 15bp; V := 17bp; X := 128bp;
  for t=1 upto 20:
    numeric col, row, bx, by;
    col := if t <= 10: 0 else: 1 fi;
    row := if t <= 10: t-1 else: t-11 fi;
    bx := col*X;  by := -row*V;
    draw thelabel.lft(dg[t], (bx-7bp, by));
    for c=0 upto 4:
      draw fullcircle scaled 2R shifted (bx + c*W, by);
      if (substring (t-1,t) of sheet) = (substring (c,c+1) of "ABCDE"):
        fill fullcircle scaled (2R-1.6bp) shifted (bx + c*W, by);
      fi
    endfor
    if t = wrongq:
      draw (bx-36bp, by+4bp) -- (bx-28bp, by-4bp);
      draw (bx-36bp, by-4bp) -- (bx-28bp, by+4bp);
    fi
  endfor
  for c=0 upto 4:
    draw thelabel(al[c], (c*W, V-5bp));
    draw thelabel(al[c], (X + c*W, V-5bp));
  endfor
  label.bot(btex $\times$ 가 붙은 하나만 틀렸다---$19$점 etex,
    (.5X+2W, -9*V - 14bp));
endfig;
\endmplibcode$$
\figcap{{\it 그림\/} 3: \.{back-20q 19 0}이 찾아낸 답안지
\.{DCEABEDCEAEBAEDBDADD}. 20번의 답 D는 ``정해지지 않는다''인데, 이 변종에서는
그것을 참으로 놓았으니 앞뒤가 맞는다. 원래 판에서 같은 자리를 차지했던 답안지와
견주어 보면 재미있다.}

@ 명령줄이 고를 수 있는 211가지 무늬를 모두 돌리면 답안지가 모두 139장 나온다.
그 가운데 19점짜리가 2장, 나머지 137장은 18점짜리다. 20번의 \opt{D}를 참으로
열어 준 것만으로 63장이 139장으로 늘었다.
@z
@x
첫째, 위의 두 자리를 고친 \.{CWEB} 원본과 211가지 무늬를 모두 견주었다.
답안지도, 검색나무의 노드 수도 한 자리 다르지 않았다. 다만 mem 수는 두 경우에서
$1$과 $3$만큼 달랐는데, 19번의 미룬 확인에서 원문이 논리곱 대신 비트곱을 써
짧은 회로가 끊기지 않는 자리 때문이다.
@y
첫째, 18번의 닿지 못하는 줄을 고친 \.{CWEB} 원본에 같은 변경 파일을 얹어
211가지 무늬를 모두 견주었다. 답안지도, 검색나무의 노드 수도 한 자리
다르지 않았다. mem 수는 다섯 경우에서 $1$이나 $2$만큼 달랐는데, 19번의 미룬
확인에서 원문이 논리곱 대신 비트곱을 써 짧은 회로가 끊기지 않는 자리 때문이다.
@z
@x
둘째, 이 프로그램과 아무것도 나눠 쓰지 않는 채점기를 따로 만들어, 나온 701장을
한 장씩 스무 문제의 우리말 뜻에서 곧바로 다시 채점했다. 대문자로 적힌 답은
주장이 참, 소문자로 적힌 답은 거짓이어야 한다. 701장 모두 맞았다.
@y
둘째, 이 프로그램과 아무것도 나눠 쓰지 않는 채점기를 따로 만들어, 나온 139장을
한 장씩 스무 문제의 우리말 뜻에서 곧바로 다시 채점했다. 대문자로 적힌 답은
주장이 참, 소문자로 적힌 답은 거짓이어야 한다. 139장 모두 맞았다.
@z
