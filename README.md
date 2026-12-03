# GWEB 예제

한국어 | [English](README.en.md)

[GWEB](https://github.com/sjnam/gweb)은 커누스와 레비의 **CWEB**을 본뜬, Go를 위한
문학적 프로그래밍 시스템이다. 이 저장소는 GWEB으로 쓴 프로그램을 모은 것으로, 커누스의
CWEB 프로그램을 옮긴 것이 가장 많다. 문서는 모두 한글로 썼고, 조판한 PDF로 읽기를
권한다.

## 빌드

빌드하려면 `gtangle`, `gweave`, 그리고 luatex(luamplib 포함)이 있어야 한다. 명령
`make`는 저장소 루트에서 부른다.

```sh
make ziptree      # ziptree/ziptree.go + ziptree/ziptree_test.go + ziptree/ziptree.pdf
make matula-big   # 변경 파일 판: matula/matula-big/matula.go + matula/matula-big/matula.pdf
make all          # 모든 예제 (변경 파일 판은 빼고)
make clean        # 생성물 삭제
```

짜 낸 뒤에는 `go run ./floyd`나 `go test ./ziptree`처럼 바로 돌릴 수 있다. 빌드하기
전에는 `go mod tidy`를 부르지 않는다. 몇몇 예제가 쓰는
[go-sgb](https://github.com/sjnam/go-sgb)가 `go.mod`에서 지워지기 때문이다.

## 예제

### 퍼즐과 놀이

* [15puzzle-korf1](15puzzle-korf1) — 15 퍼즐의 최소 수 풀이를 코르프의 반복 깊이 증가로 찾는다.
* [sliding](sliding) — 미닫이 블록 퍼즐을 두루 푸는 엔진.
* [sliding-ui](sliding-ui) — `sliding` 엔진에 브라우저 얼굴을 단다. 퍼즐을 그리고, 풀이를 움직그림으로 보고, 손으로 둔다.
* [othello](othello) — m×n 판에서 p명이 두는 일반화한 오델로를 대화형으로 진행한다.
* [topswops](topswops) — 콘웨이의 *톱스왑스*에서 가장 오래 버티는 패를 찾는다.
* [back-20q](back-20q) — 돈 우즈의 자기 지시 퍼즐 *스무 문제*를 푼다.
* [back-pi-day](back-pi-day) — 요한 더라위터르의 2018년 파이 데이 퍼즐을 푼다.
* [back-skeleton](back-skeleton) — 타케 준야의 곱셈 뼈대 퍼즐을 짓는다.
* [perfect-partition-square](perfect-partition-square) — 7의 분할 14가지를 7×7
  정사각형에 담는 마이클 켈러의 퍼즐.

### 체스판

* [nqueens-somers](nqueens-somers) — N 여왕 문제의 해를 세는 제프 소머즈의 기법을 풀어 설명한다.
* [nqueens-takaken](nqueens-takaken) — 다카켄의 여덟 대칭과 고루틴으로 N 여왕을 더
  쥐어짠다.
* [queenon-partition](queenon-partition) — 심킨이 n-퀸 개수의 점근에 쓴 칸 나누기를 그린다.
* [infty-queens](infty-queens) — 끝없는 체스판에 여왕을 탐욕스럽게 놓아 가는 수열(OEIS A065188)을 계산한다.
* [back-warnsdorf](back-warnsdorf) — 바른스도르프 규칙을 따르는 나이트 투어를 동률의 갈림까지 모두 훑는다.
* [perec](perec) — 조르주 페렉의 *인생 사용법*을 그 두 제약에서 다시 짓는다.

### 그레이 부호로 늘어놓기

* [koda-ruskey](koda-ruskey) — *숲 포셋의 이상*을 그레이 부호로 모두 만들어 낸다.
* [li-ruskey](li-ruskey) — 방향 그래프의 제약을 지키는 0/1 라벨링을 그레이 경로로 늘어놓는다.
* [spiders](spiders) — `koda-ruskey`와 `li-ruskey`의 문제를 다른 쪽에서 풀어 삼부작을 닫는다.
* [grayspan](grayspan) — 그래프의 신장 나무를 이웃끼리 변 하나만 다르게 모두 늘어놓는다.
* [spspan](spspan) — 직병렬 그래프의 신장 나무를 이웃끼리 변 하나만 다르게 모두 늘어놓는다.
* [grayspspan](grayspspan) — `grayspan`과 `spspan`을 합쳐 신장 나무를 O(m+n+t)
  시간에 그레이 순서로 늘어놓는다.
* [spgraph](spgraph) — `spspan`의 직병렬 식을 SGB 그래프 파일로 바꾸어 `grayspan`과 견줄 수 있게 한다.

### 그래프와 나무

* [tarjan-strong](tarjan-strong) — 타잔의 강한 성분(알고리즘 7.4.1.2T).
* [tarjan-strong-and-weak](tarjan-strong-and-weak) — 강한 성분과 커누스의 *약한 성분*(알고리즘 7.4.1.2W).
* [hopcroft-karp](hopcroft-karp) — 이분 그래프의 최대 매칭을 홉크로프트와 카프의 알고리즘으로 찾는다.
* [matula](matula) — 자유 나무가 다른 자유 나무의 부분 나무와 동형인지 마툴라의 알고리즘으로 판정한다.
* [canonize-bidigraph](canonize-bidigraph) — 양방향 그래프의 정규형을 구한다.
* [back-graceful](back-graceful) — 그래프의 *우아한 이름표*를 모두 찾는다.

### 낱말과 부호

* [commafree-eastman](commafree-eastman) — 쉼표 없는 부호를 짓는 이스트먼의 1965년 알고리즘.
* [back-commafree4](back-commafree4) — 길이 4인 콤마 없는 부호 가운데 가장 큰 것을 되짚어 찾기로 찾는다.
* [co-debruijn](co-debruijn) — 드 브루인 순환을 코루틴으로 엮어 만든다. 커누스의
  흉내 낸 코루틴과 `iter.Pull` 판을 나란히 둔다.
* [enigmatic-puzzle](enigmatic-puzzle) — TAOCP 7.2.2.8의 125글자짜리 에니그마 암호문을 깬다.
* [wordcube](wordcube) — 다섯 글자 낱말로 대칭 5×5×5 낱말 정육면체를 짓는다.

### 도형과 무늬

* [polynum](polynum) — 고정 다항체를 세는 Jensen의 전이 행렬 방법.
* [back-dissect](back-dissect) — 정사각형을 조각으로 잘라 다른 모양을 채우는 방법을 모두 찾는다.
* [hyperbolic](hyperbolic) — 36°-45°-90° 삼각형으로 쌍곡 평면을 덮는 타일링을 셈한다.
* [dragon-calc](dragon-calc) — 데킹의 일반화된 용 곡선과 타일 계산을 위한 대화형 계산기.
* [celtic-paths](celtic-paths) — 켈트 매듭을 커누스의 CELTICA/CELTICB 글꼴로 찍는다.

### 수와 셈

* [prime-sieve](prime-sieve) — 구간마다 돌리는 에라토스테네스의 체로 소수 간격의 기록을 찾는다.
* [ulam-gibbs](ulam-gibbs) — 울람 수를 필립 깁스의 방법으로 수십억 개 셈한다.
* [back-pdi](back-pdi) — 차수 m의 *완전 자릿수 불변수*를 모두 찾는다.
* [prjeuler152](prjeuler152) — Project Euler 152번 문제를 정확한 유리수 연산으로 푼다.
* [floyd](floyd) — √1…√50을 거의 같은 두 몫으로 가르는 플로이드의 분할 문제.
* [pipe-organ](pipe-organ) — 커누스 집의 파이프 오르간으로 낼 수 있는 소리를 세어
  TAOCP 연습문제 7.2.2-79의 해답과 견준다.

### 알고리즘과 자료 구조

* [ziptree](ziptree) — 타잔과 레비와 팀멜의 짚트리.
* [pairsums](pairsums) — 모든 부분 배열의 쌍 곱의 합 가운데 가장 큰 것을 리차오 트리로 찾는다.
* [ntt](ntt) — 고속 푸리에 변환과 수론 변환으로 가는 길잡이.
* [perm](perm) — 플로이드의 무작위 뽑기 알고리즘.
* [squint](squint) — 게으른 거듭제곱 급수를 채널 그물로 다룬다.
