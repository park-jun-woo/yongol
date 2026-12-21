# HUOAV-008

the app has OpenAPI operations and .hurl tests but no tests/smoke.hurl

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV008` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV008 smoke is false` 는 {value: 맥락["smoke"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV008 operations is empty` 는 {value: 맥락["operations"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `HUOAV008 paths is empty` 는 {value: 맥락["paths"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-008` 의 경우에
  1. `HUOAV008 smoke is false` 는 일반 규칙이다
  2. `HUOAV008 operations is empty` 는 예외 규칙이다
  3. `HUOAV008 paths is empty` 는 예외 규칙이다
  4. `HUOAV008 operations is empty` 면 `HUOAV008 smoke is false` 무효다
  5. `HUOAV008 paths is empty` 면 `HUOAV008 smoke is false` 무효다
