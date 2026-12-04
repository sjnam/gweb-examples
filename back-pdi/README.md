# back-pdi

차수 m의 *완전 자릿수 불변수*를 모두 찾는다. 곧 제 자릿수의 m제곱 합과 같은
정수로, 153 = 1³ + 5³ + 3³ 같은 것이다.

- 문서: [back-pdi.gw](back-pdi.gw)
- 바탕: 커누스의 CWEB 프로그램
- 그림: MetaPost 그림 하나

## 방법

- 자릿수를 내림차순으로 고르는 백트래킹이고, 날카로운 상하한으로 가지를 세게 쳐
  낸다.
- 큰 수는 덧셈만 있으면 되는 2진화 10진법으로 다룬다. +6 / −6 올림 요령을
  그림으로 풀어 두었다.

## 검증

마디 수가 원본과 정확히 같다.

## 빌드

저장소 루트에서 부른다. 규칙은 [../Makefile](../Makefile)에 있다.

```sh
make back-pdi  # back-pdi/back-pdi.go + back-pdi/back-pdi.pdf
make clean     # 모든 예제의 중간 파일 삭제
```
