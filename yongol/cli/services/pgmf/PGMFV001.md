# PGMFV-001

backend.auth.user_table names no DDL table of any database

## tangdown:주제

- 이 문서는 `pgmf` 의 `PGMFV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `PGMFV001 user table absent` 는 {value: 맥락["tableFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `PGMFV001 user table is empty` 는 {value: 맥락["userTable"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다

## tangdown:사안

- `PGMFV-001` 의 경우에
  1. `PGMFV001 user table absent` 는 일반 규칙이다
  2. `PGMFV001 user table is empty` 는 예외 규칙이다
  3. `PGMFV001 user table is empty` 면 `PGMFV001 user table absent` 무효다
