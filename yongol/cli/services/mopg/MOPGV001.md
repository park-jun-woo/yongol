# MOPGV-001

model query names a table that no CREATE TABLE of its database defines

## tangdown:주제

- 이 문서는 `mopg` 의 `MOPGV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `MOPGV-001 table outside tables` 는 {value: 맥락["table"], list: 맥락["tables"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `MOPGV-001 cte` 는 {value: 맥락["cte"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `MOPGV-001 catalog` 는 {value: 맥락["catalog"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `MOPGV-001` 의 경우에
  1. `MOPGV-001 table outside tables` 는 일반 규칙이다
  2. `MOPGV-001 cte` 는 예외 규칙이다
  3. `MOPGV-001 catalog` 는 예외 규칙이다
  4. `MOPGV-001 cte` 면 `MOPGV-001 table outside tables` 무효다
  5. `MOPGV-001 catalog` 면 `MOPGV-001 table outside tables` 무효다
