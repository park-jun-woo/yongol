# OAV-006Status

Apply the generated JSON error contract to 400 through 599, 4XX, 5XX and default.

## tangdown:주제

- 이 문서는 `openapi` 의 `OAV006Status` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAV-006Status response` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAV-006Status below range` 는 {value: 맥락["number"], target: 400} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다
- `OAV-006Status above range` 는 {value: 맥락["number"], target: 600} 을 기준으로 하는 `expression`.`IsAtLeast` 쓰는 규칙이다
- `OAV-006Status error group or fallback` 는 {value: 맥락["status"], list: "4XX,5XX,DEFAULT"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `OAV-006Status` 의 경우에
  1. `OAV-006Status response` 는 일반 규칙이다
  2. `OAV-006Status below range` 는 예외 규칙이다
  3. `OAV-006Status above range` 는 예외 규칙이다
  4. `OAV-006Status error group or fallback` 는 예외 규칙이다
  5. `OAV-006Status below range` 면 `OAV-006Status response` 무효다
  6. `OAV-006Status above range` 면 `OAV-006Status response` 무효다
  7. `OAV-006Status error group or fallback` 면 `OAV-006Status below range` 무효다
  8. `OAV-006Status error group or fallback` 면 `OAV-006Status above range` 무효다
