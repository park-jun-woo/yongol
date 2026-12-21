# HUOAV-007

tests/smoke.hurl has no request that calls an OpenAPI operation

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV007` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV007 called is false` 는 {value: 맥락["called"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV007 smoke is false` 는 {value: 맥락["smoke"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-007` 의 경우에
  1. `HUOAV007 called is false` 는 일반 규칙이다
  2. `HUOAV007 smoke is false` 는 예외 규칙이다
  3. `HUOAV007 smoke is false` 면 `HUOAV007 called is false` 무효다
