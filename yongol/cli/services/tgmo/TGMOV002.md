# TGMOV-002

yongol/model do passes an argument that matches no parameter of the query

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-002 argument outside parameters` 는 {value: 맥락["argument"], list: 맥락["parameters"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMOV-002 positional above 0` 은 {value: 맥락["positional"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `TGMOV-002 named equals 1` 은 {value: 맥락["named"], target: 1} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `TGMOV-002 command in copyfrom or batchexec or batchmany or batchone` 는 {value: 맥락["command"], list: "copyfrom,batchexec,batchmany,batchone"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-002` 의 경우에
  1. `TGMOV-002 argument outside parameters` 는 일반 규칙이다
  2. `TGMOV-002 positional above 0` 은 예외 규칙이다
  3. `TGMOV-002 named equals 1` 은 예외 규칙이다
  4. `TGMOV-002 command in copyfrom or batchexec or batchmany or batchone` 는 예외 규칙이다
  5. `TGMOV-002 positional above 0` 이면 `TGMOV-002 argument outside parameters` 무효다
  6. `TGMOV-002 named equals 1` 이면 `TGMOV-002 argument outside parameters` 무효다
  7. `TGMOV-002 command in copyfrom or batchexec or batchmany or batchone` 면 `TGMOV-002 argument outside parameters` 무효다
