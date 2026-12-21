# TGMFV-001

context path 맥락["current-claim"]["x"] reads a claim that backend.auth.claims does not declare (x is no claim key in kebab-case)

## tangdown:주제

- 이 문서는 `tgmf` 의 `TGMFV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMFV-001 claim outside claims` 는 {value: 맥락["claim"], list: 맥락["claims"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMFV-001 not auth` 는 {value: 맥락["auth"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `TGMFV-001 emptyClaim` 는 {value: 맥락["claim"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `TGMFV-001 root differs from current-claim` 는 {value: 맥락["root"], target: "current-claim"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `TGMFV-001 not context path` 는 {value: 맥락["contextPath"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMFV-001` 의 경우에
  1. `TGMFV-001 claim outside claims` 는 일반 규칙이다
  2. `TGMFV-001 not auth` 는 예외 규칙이다
  3. `TGMFV-001 emptyClaim` 는 예외 규칙이다
  4. `TGMFV-001 root differs from current-claim` 는 예외 규칙이다
  5. `TGMFV-001 not context path` 는 예외 규칙이다
  6. `TGMFV-001 not auth` 면 `TGMFV-001 claim outside claims` 무효다
  7. `TGMFV-001 emptyClaim` 면 `TGMFV-001 claim outside claims` 무효다
  8. `TGMFV-001 root differs from current-claim` 면 `TGMFV-001 claim outside claims` 무효다
  9. `TGMFV-001 not context path` 면 `TGMFV-001 claim outside claims` 무효다
