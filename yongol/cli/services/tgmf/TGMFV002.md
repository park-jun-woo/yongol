# TGMFV-002

rule using policy.IsInRole names a role literal that is neither in the manifest roles nor a reserved role (guest, signed, admin)

## tangdown:주제

- 이 문서는 `tgmf` 의 `TGMFV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMFV-002 role outside roles` 는 {value: 맥락["role"], list: 맥락["roles"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMFV-002 not role literal` 는 {value: 맥락["literal"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMFV-002` 의 경우에
  1. `TGMFV-002 role outside roles` 는 일반 규칙이다
  2. `TGMFV-002 not role literal` 는 예외 규칙이다
  3. `TGMFV-002 not role literal` 면 `TGMFV-002 role outside roles` 무효다
