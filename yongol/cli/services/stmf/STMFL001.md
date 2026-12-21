# STMFL-001

a bearer or hybrid app saves the token but nothing uses it, or has sign-in pages but never saves the token

## tangdown:주제

- 이 문서는 `stmf` 의 `STMFL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STMFL001 token written differs from has auth pages` 는 {value: 맥락["tokenWritten"], target: 맥락["hasAuthPages"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `STMFL001 mode absent from bearer,hybrid` 는 {value: 맥락["mode"], list: "bearer,hybrid"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STMFL001 protected calls is present` 는 {value: 맥락["protectedCalls"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `STMFL-001` 의 경우에
  1. `STMFL001 token written differs from has auth pages` 는 일반 규칙이다
  2. `STMFL001 mode absent from bearer,hybrid` 는 예외 규칙이다
  3. `STMFL001 protected calls is present` 는 예외 규칙이다
  4. `STMFL001 mode absent from bearer,hybrid` 면 `STMFL001 token written differs from has auth pages` 무효다
  5. `STMFL001 protected calls is present` 면 `STMFL001 token written differs from has auth pages` 무효다
