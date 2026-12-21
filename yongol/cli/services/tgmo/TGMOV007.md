# TGMOV-007

yongol/model do has no output, so the result of its query is dropped

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV007` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-007 outputs equals 0` 은 {value: 맥락["outputs"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `TGMOV-007 command in exec or batchexec or batchmany or batchone` 는 {value: 맥락["command"], list: "exec,batchexec,batchmany,batchone"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-007` 의 경우에
  1. `TGMOV-007 outputs equals 0` 은 일반 규칙이다
  2. `TGMOV-007 command in exec or batchexec or batchmany or batchone` 는 예외 규칙이다
  3. `TGMOV-007 command in exec or batchexec or batchmany or batchone` 면 `TGMOV-007 outputs equals 0` 무효다
