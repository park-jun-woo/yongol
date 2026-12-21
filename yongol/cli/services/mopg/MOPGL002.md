# MOPGL-002

DDL table is not named by any model query of its database

## tangdown:주제

- 이 문서는 `mopg` 의 `MOPGL002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `MOPGL-002 table outside usedTables` 는 {value: 맥락["table"], list: 맥락["usedTables"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `MOPGL-002 archived` 는 {value: 맥락["archived"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `MOPGL-002 funcManaged` 는 {value: 맥락["funcManaged"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `MOPGL-002` 의 경우에
  1. `MOPGL-002 table outside usedTables` 는 일반 규칙이다
  2. `MOPGL-002 archived` 는 예외 규칙이다
  3. `MOPGL-002 funcManaged` 는 예외 규칙이다
  4. `MOPGL-002 archived` 면 `MOPGL-002 table outside usedTables` 무효다
  5. `MOPGL-002 funcManaged` 면 `MOPGL-002 table outside usedTables` 무효다
