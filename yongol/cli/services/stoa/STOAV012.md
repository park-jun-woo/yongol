# STOAV-012

data-action or data-logout names a GET OpenAPI operation

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV012` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV012 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV012 attribute equals data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV012 operation found is false` 는 {value: 맥락["operationFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `STOAV-012` 의 경우에
  1. `STOAV012 method equals GET` 는 일반 규칙이다
  2. `STOAV012 attribute equals data-fetch` 는 예외 규칙이다
  3. `STOAV012 operation found is false` 는 예외 규칙이다
  4. `STOAV012 attribute equals data-fetch` 면 `STOAV012 method equals GET` 무효다
  5. `STOAV012 operation found is false` 면 `STOAV012 method equals GET` 무효다
