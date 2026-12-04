# back-commafree4

글자 m개짜리 알파벳 위에서 길이 4인 콤마 없는 부호 가운데 가장 큰 것을 되짚어 찾기로 찾는다.

- 문서: [back-commafree4.gw](back-commafree4.gw)
- 바탕: 커누스의 CWEB `back-commafree4.w`
- 그림: MetaPost 그림 둘(콤마 없는 조건, `mem`의 배치)

## 무엇을 하나

부호어 둘을 잇대어 쓴 이음매에 걸친 네 글자가 다시 부호어가 되지 않도록 부호어를 고른다.
1963년 Laxdal은 m=4에서 가장 큰 부호가 동치류 수 60이 아니라 57임을 보였다. 이 프로그램은
그 결과를 다시 얻는다.

- 낱말은 초록(고름)·빨강(제외)·파랑(미정)의 세 빛깔을 띤다.
- 앞토막·뒤토막 목록과 동치류 목록을 `mem` 한 배열에 두고, 바꿈은 도장 붙은 되돌림 스택으로 무른다.
- 금지된 뒤토막·앞토막 짝을 담은 *독 목록*이 콤마 없는 조건을 지킨다.

원문과 같은 해를 같은 차례로 찍고, mem·노드 수까지 원문과 같다. 원문의 `store`가 주소를
`short`로 받아 m=7에서 탈이 나는 버그는 이 판에는 없다.

## 실행

인자는 원문 그대로다. 첫 인자가 m, 둘째가 목표 크기이고, 인자를 더 붙일수록 말이 많아진다.

```sh
go run ./back-commafree4 4 57          # 크기 57인 부호 1152개
go run ./back-commafree4 4 58          # 해 없음: m=4의 최대는 57
go run ./back-commafree4 3 18 profile  # 끝에 층별 노드 수도 찍는다
```

## 빌드

저장소 루트에서 부른다. 규칙은 [../Makefile](../Makefile)에 있다.

```sh
make back-commafree4  # back-commafree4/back-commafree4.go + back-commafree4/back-commafree4.pdf
make clean            # 모든 예제의 중간 파일 삭제
```
