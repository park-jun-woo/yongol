# TGMFV-004

TANGDOWN document refers to tangstd/session, tangstd/cache or tangstd/file, but manifest.yaml has no session:, cache: or file: block for it

## tangdown:주제

- 이 문서는 `tgmf` 의 `TGMFV004` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMFV-004 backend outside declared` 는 {value: 맥락["backend"], list: 맥락["declared"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMFV-004 backend outside builtins` 는 {value: 맥락["backend"], list: 맥락["builtins"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMFV-004 not tangstd` 는 {value: 맥락["standard"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMFV-004` 의 경우에
  1. `TGMFV-004 backend outside declared` 는 일반 규칙이다
  2. `TGMFV-004 backend outside builtins` 는 예외 규칙이다
  3. `TGMFV-004 not tangstd` 는 예외 규칙이다
  4. `TGMFV-004 backend outside builtins` 면 `TGMFV-004 backend outside declared` 무효다
  5. `TGMFV-004 not tangstd` 면 `TGMFV-004 backend outside declared` 무효다
