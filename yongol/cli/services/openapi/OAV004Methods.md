# OAV-004Methods

The router compares parameter names only within the same HTTP method.

## tangdown:주제

- 이 문서는 `openapi` 의 `OAV004Methods` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAV-004Methods common method` 는 {value: 맥락["methods"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안

- `OAV-004Methods` 의 경우에
  1. `OAV-004Methods common method` 는 일반 규칙이다
