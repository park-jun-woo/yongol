# OCV-001Catalog

Diagnostic commands reserve the catalog input.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Catalog` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Catalog diagnostics declared` 는 {value: 맥락["diagnostics"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `OCV-001Catalog catalog free` 는 {value: 맥락["catalog"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Catalog` 의 경우에
  1. `OCV-001Catalog diagnostics declared` 는 일반 규칙이다
  2. `OCV-001Catalog catalog free` 는 예외 규칙이다
  3. `OCV-001Catalog catalog free` 면 `OCV-001Catalog diagnostics declared` 무효다
