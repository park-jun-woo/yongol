# OCV-001Flag

Flag names cannot start with a dash, contain separators or collide with inputs and built-ins.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Flag` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Flag invalid flag` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OCV-001Flag valid flag name` 는 {value: 맥락["name"], pattern: "^[^-= \\t\\r\\n][^= \\t\\r\\n]*$"} 을 기준으로 하는 `expression`.`MatchesPattern` 쓰는 규칙이다
- `OCV-001Flag occupied name` 는 {value: 맥락["seen"], key: 맥락["name"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Flag` 의 경우에
  1. `OCV-001Flag invalid flag` 는 일반 규칙이다
  2. `OCV-001Flag valid flag name` 는 예외 규칙이다
  3. `OCV-001Flag occupied name` 는 예외 규칙이다
  4. `OCV-001Flag valid flag name` 면 `OCV-001Flag invalid flag` 무효다
  5. `OCV-001Flag occupied name` 면 `OCV-001Flag valid flag name` 무효다
