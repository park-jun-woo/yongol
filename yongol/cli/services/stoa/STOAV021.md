# STOAV-021

data-action calls a non-GET OpenAPI operation and names no data-redirect page

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV021` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV021 attribute equals data-action` 는 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV021 operation found is false` 는 {value: 맥락["operationFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV021 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV021 redirect is true` 는 {value: 맥락["redirect"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV021 success handler is true` 는 {value: 맥락["successHandler"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `STOAV-021` 의 경우에
  1. `STOAV021 attribute equals data-action` 는 일반 규칙이다
  2. `STOAV021 operation found is false` 는 예외 규칙이다
  3. `STOAV021 method equals GET` 는 예외 규칙이다
  4. `STOAV021 redirect is true` 는 예외 규칙이다
  5. `STOAV021 success handler is true` 는 예외 규칙이다
  6. `STOAV021 operation found is false` 면 `STOAV021 attribute equals data-action` 무효다
  7. `STOAV021 method equals GET` 면 `STOAV021 attribute equals data-action` 무효다
  8. `STOAV021 redirect is true` 면 `STOAV021 attribute equals data-action` 무효다
  9. `STOAV021 success handler is true` 면 `STOAV021 attribute equals data-action` 무효다
