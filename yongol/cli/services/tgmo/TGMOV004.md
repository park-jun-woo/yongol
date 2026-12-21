# TGMOV-004

yongol/model do on a one-parameter query passes other than exactly one argument

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV004` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-004 arguments differs from 1` 은 {value: 맥락["arguments"], target: 1} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `TGMOV-004 parameters differs from 1` 은 {value: 맥락["parameters"], target: 1} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `TGMOV-004 command in copyfrom or batchexec or batchmany or batchone` 는 {value: 맥락["command"], list: "copyfrom,batchexec,batchmany,batchone"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-004` 의 경우에
  1. `TGMOV-004 arguments differs from 1` 은 일반 규칙이다
  2. `TGMOV-004 parameters differs from 1` 은 예외 규칙이다
  3. `TGMOV-004 command in copyfrom or batchexec or batchmany or batchone` 는 예외 규칙이다
  4. `TGMOV-004 parameters differs from 1` 이면 `TGMOV-004 arguments differs from 1` 무효다
  5. `TGMOV-004 command in copyfrom or batchexec or batchmany or batchone` 면 `TGMOV-004 arguments differs from 1` 무효다
