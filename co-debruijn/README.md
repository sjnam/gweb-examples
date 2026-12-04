# co-debruijn

이진 드 브루인 순환을 TAOCP 7.2.1.1의 알고리즘 R과 D를 코루틴으로 엮어 만든다.

- 문서: [co-debruijn.gw](co-debruijn.gw)
- 바탕: 커누스의 CWEB `co-debruijn.w`
- 그림: MetaPost 그림 하나(차수 10에서 코루틴 아홉 개가 서로 부르는 모양)

## 두 구현

- **흉내 낸 코루틴(기본)**: 원문 그대로다. 코루틴마다 다음에 이어 갈 자리를
  배열에 적어 두고, 다시 불리면 `switch`와 `goto`로 그 자리에 뛰어든다.
- **진짜 코루틴(`-pull`)**: 같은 두 알고리즘을 `iter.Pull`로 짰다. 자리 배열,
  `switch` 입구, 코루틴 복제가 모두 사라지고 단계들은 줄 대 줄로 남는다.

두 구현은 같은 비트열을 낸다. 차수 2부터 20까지 원문의 C 프로그램과 출력이
같은지 확인했다.

## 실행

차수 n이면 한 주기 2^n비트를 한 줄로 찍는다. 플래그 `-n`이 차수를 바꾼다(기본
10, 2 이상 62 이하).

```sh
go run ./co-debruijn              # 원문대로 n=10, 1024비트
go run ./co-debruijn -n 3         # 00011101
go run ./co-debruijn -pull -n 3   # 같은 것을 iter.Pull로
```

## 빌드

저장소 루트에서 부른다. 규칙은 [../Makefile](../Makefile)에 있다.

```sh
make co-debruijn  # co-debruijn/co-debruijn.go + co-debruijn/co-debruijn.pdf
make clean        # 모든 예제의 중간 파일 삭제
```
