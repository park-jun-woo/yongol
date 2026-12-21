# STOAV-019

value type of a data-in entry of a component does not fit the prop type of its contract

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV019` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV019 source kind absent from target kinds` 는 {value: 맥락["sourceKind"], list: 맥락["targetKinds"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV019 source known is false` 는 {value: 맥락["sourceKnown"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV019 target known is false` 는 {value: 맥락["targetKnown"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV019 source kind equals null` 는 {value: 맥락["sourceKind"], target: "null"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV019 nullable is false` 는 {value: 맥락["nullable"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV019 source kind equals integer` 는 {value: 맥락["sourceKind"], target: "integer"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV019 number allowed is false` 는 {value: 맥락["numberAllowed"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `STOAV-019` 의 경우에
  1. `STOAV019 source kind absent from target kinds` 는 일반 규칙이다
  2. `STOAV019 source known is false` 는 예외 규칙이다
  3. `STOAV019 target known is false` 는 예외 규칙이다
  4. `STOAV019 source kind equals null` 는 예외 규칙이다
  5. `STOAV019 nullable is false` 는 예외 규칙이다
  6. `STOAV019 source kind equals integer` 는 예외 규칙이다
  7. `STOAV019 number allowed is false` 는 예외 규칙이다
  8. `STOAV019 source known is false` 면 `STOAV019 source kind absent from target kinds` 무효다
  9. `STOAV019 target known is false` 면 `STOAV019 source kind absent from target kinds` 무효다
  10. `STOAV019 source kind equals null` 면 `STOAV019 source kind absent from target kinds` 무효다
  11. `STOAV019 nullable is false` 면 `STOAV019 source kind equals null` 무효다
  12. `STOAV019 source kind equals integer` 면 `STOAV019 source kind absent from target kinds` 무효다
  13. `STOAV019 number allowed is false` 면 `STOAV019 source kind equals integer` 무효다
