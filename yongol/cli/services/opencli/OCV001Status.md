# OCV-001Status

An exit status can be assigned only once in the same scope.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Status` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Status repeated status` 는 {value: 맥락["seen"], key: 맥락["status"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Status` 의 경우에
  1. `OCV-001Status repeated status` 는 일반 규칙이다
