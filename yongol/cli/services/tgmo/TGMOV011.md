# TGMOV-011

flow document judges transition "A → B" of a resource table, but a yongol/model do sets that table's state column to a string literal other than B

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV011` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-011 literal outside destinations` 는 {value: 맥락["literal"], list: 맥락["destinations"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMOV-011 not stringLiteral` 는 {value: 맥락["stringLiteral"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `TGMOV-011 parameter outside stateParameters` 는 {value: 맥락["parameter"], list: 맥락["stateParameters"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMOV-011 emptyColumn` 는 {value: 맥락["column"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `TGMOV-011 no parameter` 는 {value: 맥락["parameterFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-011` 의 경우에
  1. `TGMOV-011 literal outside destinations` 는 일반 규칙이다
  2. `TGMOV-011 not stringLiteral` 는 예외 규칙이다
  3. `TGMOV-011 parameter outside stateParameters` 는 예외 규칙이다
  4. `TGMOV-011 emptyColumn` 는 예외 규칙이다
  5. `TGMOV-011 no parameter` 는 예외 규칙이다
  6. `TGMOV-011 not stringLiteral` 면 `TGMOV-011 literal outside destinations` 무효다
  7. `TGMOV-011 parameter outside stateParameters` 면 `TGMOV-011 literal outside destinations` 무효다
  8. `TGMOV-011 emptyColumn` 면 `TGMOV-011 literal outside destinations` 무효다
  9. `TGMOV-011 no parameter` 면 `TGMOV-011 literal outside destinations` 무효다
