# pairsums

모든 부분 배열에 대한 쌍 곱의 합 가운데 가장 큰 것을 찾는다.

- 문서: [pairsums.gw](pairsums.gw)

## 방법

1. 항등식 value = (S²−Q)/2와 누적합 비틀기가 이것을 직선 가족의 위 포락선 문제로
   바꾼다.
2. 그것을 **리차오 트리**로 O(n log n)에 푼다. 마디의 양 끝점에서 승패가 갈리지
   않는 직선은 일찍 멈추게 하여, 한 연산이 평균 두 걸음에서 다섯 걸음 남짓만 내려간다.
3. 입력은 통째로 읽어 바이트를 곧바로 수로 바꾼다.

## 빌드

저장소 루트에서 부른다. 규칙은 [../Makefile](../Makefile)에 있다.

```sh
make pairsums  # pairsums/pairsums.go + pairsums/pairsums.pdf
make clean     # 모든 예제의 중간 파일 삭제
```
