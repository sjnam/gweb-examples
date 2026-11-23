# floyd

플로이드의 분할 문제를 푼다. 커누스가 *장난감 문제는 쓸모 있는가?*에서 다룬
고전적인 "장난감 문제"로, √1…√50을 거의 같은 두 몫으로 가른다.

- 문서: [floyd.gw](floyd.gw)

## 방법

문학적으로 푼 풀이이고, 다음을 차례로 다룬다.

- 중간에서 만나기 탐색
- 그레이 부호 열거
- 보정 덧셈
- 패키지 `math/big`으로 하는 검증

## 빌드

저장소 루트에서 부른다. 규칙은 [../Makefile](../Makefile)에 있다.

```sh
make floyd  # floyd/floyd.go + floyd/floyd.pdf
make clean  # 모든 예제의 생성물 삭제
```
