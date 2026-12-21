# TGMOV-006

flow document reads 맥락[key][field] where key holds a model query result that has no column field

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV006` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-006 key outside keys` 는 {value: 맥락["key"], list: 맥락["keys"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMOV-006 steps below 2` 는 {value: 맥락["steps"], target: 2} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다
- `TGMOV-006 opaque` 는 {value: 맥락["opaque"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `TGMOV-006 not shapeFound` 는 {value: 맥락["shapeFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-006` 의 경우에
  1. `TGMOV-006 key outside keys` 는 일반 규칙이다
  2. `TGMOV-006 steps below 2` 는 예외 규칙이다
  3. `TGMOV-006 opaque` 는 예외 규칙이다
  4. `TGMOV-006 not shapeFound` 는 예외 규칙이다
  5. `TGMOV-006 steps below 2` 면 `TGMOV-006 key outside keys` 무효다
  6. `TGMOV-006 opaque` 면 `TGMOV-006 key outside keys` 무효다
  7. `TGMOV-006 not shapeFound` 면 `TGMOV-006 key outside keys` 무효다
