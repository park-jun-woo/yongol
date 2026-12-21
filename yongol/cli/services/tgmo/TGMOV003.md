# TGMOV-003

yongol/model do supplies no argument for a parameter of the query

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-003 parameter outside arguments` 는 {value: 맥락["parameter"], list: 맥락["arguments"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMOV-003 positional above 0` 은 {value: 맥락["positional"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `TGMOV-003 named below 2` 는 {value: 맥락["named"], target: 2} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다
- `TGMOV-003 nullable` 는 {value: 맥락["nullable"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `TGMOV-003 command in copyfrom or batchexec or batchmany or batchone` 는 {value: 맥락["command"], list: "copyfrom,batchexec,batchmany,batchone"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-003` 의 경우에
  1. `TGMOV-003 parameter outside arguments` 는 일반 규칙이다
  2. `TGMOV-003 positional above 0` 은 예외 규칙이다
  3. `TGMOV-003 named below 2` 는 예외 규칙이다
  4. `TGMOV-003 nullable` 는 예외 규칙이다
  5. `TGMOV-003 command in copyfrom or batchexec or batchmany or batchone` 는 예외 규칙이다
  6. `TGMOV-003 positional above 0` 이면 `TGMOV-003 parameter outside arguments` 무효다
  7. `TGMOV-003 named below 2` 면 `TGMOV-003 parameter outside arguments` 무효다
  8. `TGMOV-003 nullable` 면 `TGMOV-003 parameter outside arguments` 무효다
  9. `TGMOV-003 command in copyfrom or batchexec or batchmany or batchone` 면 `TGMOV-003 parameter outside arguments` 무효다
