# PGMFV-004

role of the root roles is not allowed by the CHECK (col IN (...)) of the role claim's user_table column

## tangdown:주제

- 이 문서는 `pgmf` 의 `PGMFV004` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `PGMFV004 role not allowed` 는 {value: 맥락["allowed"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `PGMFV004 role claim is false` 는 {value: 맥락["roleClaim"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `PGMFV004 check found is false` 는 {value: 맥락["checkFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `PGMFV-004` 의 경우에
  1. `PGMFV004 role not allowed` 는 일반 규칙이다
  2. `PGMFV004 role claim is false` 는 예외 규칙이다
  3. `PGMFV004 check found is false` 는 예외 규칙이다
  4. `PGMFV004 role claim is false` 면 `PGMFV004 role not allowed` 무효다
  5. `PGMFV004 check found is false` 면 `PGMFV004 role not allowed` 무효다
