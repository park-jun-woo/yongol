# TGPGV-003

resource document reads 맥락["<row key>"]["<column>"] where the row key is a DDL table's and the column is not a column of it

## tangdown:주제

- 이 문서는 `tgpg` 의 `TGPGV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGPGV-003 column outside columns` 는 {value: 맥락["column"], list: 맥락["columns"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGPGV-003 steps below 2` 는 {value: 맥락["steps"], target: 2} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다
- `TGPGV-003 not tableFound` 는 {value: 맥락["tableFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGPGV-003` 의 경우에
  1. `TGPGV-003 column outside columns` 는 일반 규칙이다
  2. `TGPGV-003 steps below 2` 는 예외 규칙이다
  3. `TGPGV-003 not tableFound` 는 예외 규칙이다
  4. `TGPGV-003 steps below 2` 면 `TGPGV-003 column outside columns` 무효다
  5. `TGPGV-003 not tableFound` 면 `TGPGV-003 column outside columns` 무효다
