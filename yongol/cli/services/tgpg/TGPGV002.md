# TGPGV-002

transition "A → B" of a resource document names a state that the state column's CHECK (col IN (...)) does not allow

## tangdown:주제

- 이 문서는 `tgpg` 의 `TGPGV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGPGV-002 state outside allowedStates` 는 {value: 맥락["state"], list: 맥락["allowedStates"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGPGV-002 emptyColumn` 는 {value: 맥락["column"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `TGPGV-002 not checkFound` 는 {value: 맥락["checkFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGPGV-002` 의 경우에
  1. `TGPGV-002 state outside allowedStates` 는 일반 규칙이다
  2. `TGPGV-002 emptyColumn` 는 예외 규칙이다
  3. `TGPGV-002 not checkFound` 는 예외 규칙이다
  4. `TGPGV-002 emptyColumn` 면 `TGPGV-002 state outside allowedStates` 무효다
  5. `TGPGV-002 not checkFound` 면 `TGPGV-002 state outside allowedStates` 무효다
