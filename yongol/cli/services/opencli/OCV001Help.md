# OCV-001Help

The root help command receives parser errors through usage-error.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Help` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Help reserved input occupied` 는 {value: 맥락["input"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `OCV-001Help other command` 는 {value: 맥락["command"], target: 맥락["help"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Help` 의 경우에
  1. `OCV-001Help reserved input occupied` 는 일반 규칙이다
  2. `OCV-001Help other command` 는 예외 규칙이다
  3. `OCV-001Help other command` 면 `OCV-001Help reserved input occupied` 무효다
