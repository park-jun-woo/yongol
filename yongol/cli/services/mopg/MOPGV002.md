# MOPGV-002

model query result column t.col (or an INSERT's RETURNING col) is not a column of that DDL table

## tangdown:주제

- 이 문서는 `mopg` 의 `MOPGV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `MOPGV-002 column outside columns` 는 {value: 맥락["column"], list: 맥락["columns"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `MOPGV-002 cte` 는 {value: 맥락["cte"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `MOPGV-002 not resolvedSource` 는 {value: 맥락["resolvedSource"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `MOPGV-002 not tableFound` 는 {value: 맥락["tableFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `MOPGV-002` 의 경우에
  1. `MOPGV-002 column outside columns` 는 일반 규칙이다
  2. `MOPGV-002 cte` 는 예외 규칙이다
  3. `MOPGV-002 not resolvedSource` 는 예외 규칙이다
  4. `MOPGV-002 not tableFound` 는 예외 규칙이다
  5. `MOPGV-002 cte` 면 `MOPGV-002 column outside columns` 무효다
  6. `MOPGV-002 not resolvedSource` 면 `MOPGV-002 column outside columns` 무효다
  7. `MOPGV-002 not tableFound` 면 `MOPGV-002 column outside columns` 무효다
