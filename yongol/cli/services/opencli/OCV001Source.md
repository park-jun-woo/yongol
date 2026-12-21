# OCV-001Source

Only environment variables are supported as alternative flag sources.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Source` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Source unsupported source` 는 {value: 맥락["source"], target: "$ENV"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Source` 의 경우에
  1. `OCV-001Source unsupported source` 는 일반 규칙이다
