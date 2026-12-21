# TGMFV-003

claims object of auth.IssueToken or auth.RefreshToken writes a key that backend.auth.claims does not declare

## tangdown:주제

- 이 문서는 `tgmf` 의 `TGMFV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMFV-003 key outside claims` 는 {value: 맥락["key"], list: 맥락["claims"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMFV-003 not auth` 는 {value: 맥락["auth"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMFV-003` 의 경우에
  1. `TGMFV-003 key outside claims` 는 일반 규칙이다
  2. `TGMFV-003 not auth` 는 예외 규칙이다
  3. `TGMFV-003 not auth` 면 `TGMFV-003 key outside claims` 무효다
