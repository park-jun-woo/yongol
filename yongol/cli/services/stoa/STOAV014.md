# STOAV-014

fetch or action does not fill a path parameter or required query parameter of its OpenAPI operation in data-in

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV014` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV014 parameter not supplied` 는 {value: 맥락["inputFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV014 location absent from path,query` 는 {value: 맥락["location"], list: "path,query"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV014 location equals query` 는 {value: 맥락["location"], target: "query"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV014 required is true` 는 {value: 맥락["required"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV014 attribute absent from data-fetch,data-action` 는 {value: 맥락["attribute"], list: "data-fetch,data-action"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV014 attribute equals data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV014 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV014 attribute equals data-action` 는 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV014 method differs from GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `STOAV-014` 의 경우에
  1. `STOAV014 parameter not supplied` 는 일반 규칙이다
  2. `STOAV014 location absent from path,query` 는 예외 규칙이다
  3. `STOAV014 location equals query` 는 예외 규칙이다
  4. `STOAV014 required is true` 는 예외 규칙이다
  5. `STOAV014 attribute absent from data-fetch,data-action` 는 예외 규칙이다
  6. `STOAV014 attribute equals data-fetch` 는 예외 규칙이다
  7. `STOAV014 method equals GET` 는 예외 규칙이다
  8. `STOAV014 attribute equals data-action` 는 예외 규칙이다
  9. `STOAV014 method differs from GET` 는 예외 규칙이다
  10. `STOAV014 location absent from path,query` 면 `STOAV014 parameter not supplied` 무효다
  11. `STOAV014 location equals query` 면 `STOAV014 parameter not supplied` 무효다
  12. `STOAV014 required is true` 면 `STOAV014 location equals query` 무효다
  13. `STOAV014 attribute absent from data-fetch,data-action` 면 `STOAV014 parameter not supplied` 무효다
  14. `STOAV014 attribute equals data-fetch` 면 `STOAV014 parameter not supplied` 무효다
  15. `STOAV014 method equals GET` 면 `STOAV014 attribute equals data-fetch` 무효다
  16. `STOAV014 attribute equals data-action` 면 `STOAV014 parameter not supplied` 무효다
  17. `STOAV014 method differs from GET` 면 `STOAV014 attribute equals data-action` 무효다
