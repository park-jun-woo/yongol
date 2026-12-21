# OAPGV-007

property declares an enum but its column has no CHECK (col IN (...))

## tangdown:주제

- 이 문서는 `oapg` 의 `OAPGV007` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAPGV-007 enumCount above 0` 은 {value: 맥락["enumCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `OAPGV-007 checkCount above 0` 은 {value: 맥락["checkCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `OAPGV-007` 의 경우에
  1. `OAPGV-007 enumCount above 0` 은 일반 규칙이다
  2. `OAPGV-007 checkCount above 0` 은 예외 규칙이다
  3. `OAPGV-007 checkCount above 0` 이면 `OAPGV-007 enumCount above 0` 무효다
