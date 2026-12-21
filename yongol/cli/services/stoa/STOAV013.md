# STOAV-013

data-in of a fetch or action names no argument of its OpenAPI operation (a path or query parameter, or a top-level request body field of an action)

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV013` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV013 not a parameter` 는 {value: 맥락["parameterFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV013 attribute differs from data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `STOAV013 body found is false` 는 {value: 맥락["bodyFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV013 property equals missing` 는 {value: 맥락["propertyMissing"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV013 attribute absent from data-fetch,data-action` 는 {value: 맥락["attribute"], list: "data-fetch,data-action"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV013 attribute equals data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV013 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV013 attribute equals data-action` 는 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV013 method differs from GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `STOAV-013` 의 경우에
  1. `STOAV013 not a parameter` 는 일반 규칙이다
  2. `STOAV013 attribute differs from data-fetch` 는 예외 규칙이다
  3. `STOAV013 body found is false` 는 예외 규칙이다
  4. `STOAV013 property equals missing` 는 예외 규칙이다
  5. `STOAV013 attribute absent from data-fetch,data-action` 는 예외 규칙이다
  6. `STOAV013 attribute equals data-fetch` 는 예외 규칙이다
  7. `STOAV013 method equals GET` 는 예외 규칙이다
  8. `STOAV013 attribute equals data-action` 는 예외 규칙이다
  9. `STOAV013 method differs from GET` 는 예외 규칙이다
  10. `STOAV013 attribute differs from data-fetch` 면 `STOAV013 not a parameter` 무효다
  11. `STOAV013 body found is false` 면 `STOAV013 attribute differs from data-fetch` 무효다
  12. `STOAV013 property equals missing` 면 `STOAV013 attribute differs from data-fetch` 무효다
  13. `STOAV013 attribute absent from data-fetch,data-action` 면 `STOAV013 not a parameter` 무효다
  14. `STOAV013 attribute equals data-fetch` 면 `STOAV013 not a parameter` 무효다
  15. `STOAV013 method equals GET` 면 `STOAV013 attribute equals data-fetch` 무효다
  16. `STOAV013 attribute equals data-action` 면 `STOAV013 not a parameter` 무효다
  17. `STOAV013 method differs from GET` 면 `STOAV013 attribute equals data-action` 무효다
