# STMFV-003

an action writes a ctx["session"] field that is neither frontend.auth.token_field nor refresh_field

## tangdown:주제

- 이 문서는 `stmf` 의 `STMFV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `unknown session field` 는 {value: 맥락["sessionField"], list: 맥락["declaredFields"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다

## tangdown:사안

- `STMFV-003` 의 경우에
  1. `unknown session field` 는 일반 규칙이다
