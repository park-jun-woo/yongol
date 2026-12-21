# STMFV-001

보호된 호출이 있으나 세션에 아무것도 쓰지 않거나 갱신 필드만 쓴다. 다른 필드의 오기는 STMFV-003에서 보고한다.

## tangdown:주제

- 이 문서는 `stmf` 의 `STMFV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STMFV001 보호된 호출` 은 {value: 맥락["protectedCalls"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `STMFV001 토큰 미사용 모드` 는 {value: 맥락["mode"], list: "bearer,hybrid"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STMFV001 세션 기록` 은 {value: 맥락["fieldCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `STMFV001 갱신 필드 기록` 은 {value: 맥락["refresh"], list: 맥락["fields"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `STMFV001 갱신 필드 미설정` 은 {value: 맥락["refresh"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `STMFV001 서로 다른 필드 기록` 은 {value: 맥락["fieldCount"], target: 1} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `STMFV-001` 의 경우에
  1. `STMFV001 보호된 호출` 은 일반 규칙이다
  2. `STMFV001 토큰 미사용 모드` 는 예외 규칙이다
  3. `STMFV001 세션 기록` 은 예외 규칙이다
  4. `STMFV001 갱신 필드 기록` 은 예외 규칙이다
  5. `STMFV001 갱신 필드 미설정` 은 예외 규칙이다
  6. `STMFV001 서로 다른 필드 기록` 은 예외 규칙이다
  7. `STMFV001 토큰 미사용 모드` 면 `STMFV001 보호된 호출` 무효다
  8. `STMFV001 세션 기록` 이면 `STMFV001 보호된 호출` 무효다
  9. `STMFV001 갱신 필드 기록` 이면 `STMFV001 세션 기록` 무효다
  10. `STMFV001 갱신 필드 미설정` 이면 `STMFV001 갱신 필드 기록` 무효다
  11. `STMFV001 서로 다른 필드 기록` 이면 `STMFV001 갱신 필드 기록` 무효다
