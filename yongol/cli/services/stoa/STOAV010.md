# STOAV-010

data-fetch, data-action or data-logout names an operationId that the OpenAPI document of its app does not have

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV010` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV010 operation not found` 는 {value: 맥락["operationFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `STOAV-010` 의 경우에
  1. `STOAV010 operation not found` 는 일반 규칙이다
