# OCV-001Name

Command segments and aliases must be unique within a parent command.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Name` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Name invalid command` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OCV-001Name valid segment` 는 {value: 맥락["name"], pattern: "^[^- \\t\\r\\n][^ \\t\\r\\n]*$"} 을 기준으로 하는 `expression`.`MatchesPattern` 쓰는 규칙이다
- `OCV-001Name occupied path` 는 {value: 맥락["seen"], key: 맥락["path"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Name` 의 경우에
  1. `OCV-001Name invalid command` 는 일반 규칙이다
  2. `OCV-001Name valid segment` 는 예외 규칙이다
  3. `OCV-001Name occupied path` 는 예외 규칙이다
  4. `OCV-001Name valid segment` 면 `OCV-001Name invalid command` 무효다
  5. `OCV-001Name occupied path` 면 `OCV-001Name valid segment` 무효다
