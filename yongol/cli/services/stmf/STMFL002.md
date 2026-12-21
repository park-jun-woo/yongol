# STMFL-002

frontend.auth.refresh_field is declared, but an app that saves the token never writes ctx["session"][refresh_field]

## tangdown:주제

- 이 문서는 `stmf` 의 `STMFL002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STMFL002 refresh field is present` 는 {value: 맥락["refreshField"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `STMFL002 token written is false` 는 {value: 맥락["tokenWritten"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STMFL002 refresh written is true` 는 {value: 맥락["refreshWritten"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `STMFL-002` 의 경우에
  1. `STMFL002 refresh field is present` 는 일반 규칙이다
  2. `STMFL002 token written is false` 는 예외 규칙이다
  3. `STMFL002 refresh written is true` 는 예외 규칙이다
  4. `STMFL002 token written is false` 면 `STMFL002 refresh field is present` 무효다
  5. `STMFL002 refresh written is true` 면 `STMFL002 refresh field is present` 무효다
