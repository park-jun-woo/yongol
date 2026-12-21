# PGMFV-002

claim key of backend.auth.claims is no column of the user_table

## tangdown:주제

- 이 문서는 `pgmf` 의 `PGMFV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `PGMFV002 claim column absent` 는 {value: 맥락["columnFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `PGMFV002 user tables is empty` 는 {value: 맥락["userTables"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `PGMFV002 claim key is empty` 는 {value: 맥락["claimKey"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `PGMFV002 claim key equals sid` 는 {value: 맥락["claimKey"], target: "sid"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `PGMFV002 session idcolumn is false` 는 {value: 맥락["sessionIDColumn"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `PGMFV-002` 의 경우에
  1. `PGMFV002 claim column absent` 는 일반 규칙이다
  2. `PGMFV002 user tables is empty` 는 예외 규칙이다
  3. `PGMFV002 claim key is empty` 는 예외 규칙이다
  4. `PGMFV002 claim key equals sid` 는 예외 규칙이다
  5. `PGMFV002 session idcolumn is false` 는 예외 규칙이다
  6. `PGMFV002 user tables is empty` 면 `PGMFV002 claim column absent` 무효다
  7. `PGMFV002 claim key is empty` 면 `PGMFV002 claim column absent` 무효다
  8. `PGMFV002 claim key equals sid` 면 `PGMFV002 claim column absent` 무효다
  9. `PGMFV002 session idcolumn is false` 면 `PGMFV002 claim key equals sid` 무효다
