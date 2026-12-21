# STMFV-002

a data-roles value of the sitemap or a page root is not a role of manifest.yaml

## tangdown:주제

- 이 문서는 `stmf` 의 `STMFV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STMFV002 role absent from roles` 는 {value: 맥락["role"], list: 맥락["roles"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STMFV002 role is empty` 는 {value: 맥락["role"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다

## tangdown:사안

- `STMFV-002` 의 경우에
  1. `STMFV002 role absent from roles` 는 일반 규칙이다
  2. `STMFV002 role is empty` 는 예외 규칙이다
  3. `STMFV002 role is empty` 면 `STMFV002 role absent from roles` 무효다
