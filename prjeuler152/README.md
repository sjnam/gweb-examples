# prjeuler152

Project Euler 152번 문제를 푼다.

- 문서: [prjeuler152.gw](prjeuler152.gw)

## 어려운 점

핵심이자 재미는 합을 부동소수점으로 견줄 수 없다는 데 있다.

- $1/n^2$ 항을 더할 때는 정확한 유리수 연산이 필요하다.
- $2^{79}$개의 부분집합을 모두 도는 무차별 방법은 불가능하다.

## 실행

인자 없이 부르면 문제대로 2부터 80까지의 분모를 써서 답 301을 찍는다.
플래그 `-n`은 분모의 상한 N을 바꾼다. 공통분모가 `int64`에 드는
124까지 된다.

```sh
go run ./prjeuler152              # 301
go run ./prjeuler152 -n 100       # 19860
go run ./prjeuler152 -n 124       # 532715
go run ./prjeuler152 -n 45 -all   # 답 셋을 저마다 분모 집합으로 찍는다
```

## 빌드

저장소 루트에서 부른다. 규칙은 [../Makefile](../Makefile)에 있다.

```sh
make prjeuler152  # prjeuler152/prjeuler152.go + prjeuler152/prjeuler152.pdf
make clean        # 모든 예제의 중간 파일 삭제
```
