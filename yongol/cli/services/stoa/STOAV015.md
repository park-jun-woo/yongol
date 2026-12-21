# STOAV-015

data-action does not send a required request body field of its OpenAPI operation

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV015` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV015 required field absent` 는 {value: 맥락["fieldFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV015 input found is false` 는 {value: 맥락["inputFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV015 bare is true` 는 {value: 맥락["bare"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV015 event property equals missing` 는 {value: 맥락["eventPropertyMissing"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV015 attribute absent from data-fetch,data-action` 는 {value: 맥락["attribute"], list: "data-fetch,data-action"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV015 attribute equals data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV015 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV015 attribute equals data-action` 는 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV015 method differs from GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `STOAV-015` 의 경우에
  1. `STOAV015 required field absent` 는 일반 규칙이다
  2. `STOAV015 input found is false` 는 예외 규칙이다
  3. `STOAV015 bare is true` 는 예외 규칙이다
  4. `STOAV015 event property equals missing` 는 예외 규칙이다
  5. `STOAV015 attribute absent from data-fetch,data-action` 는 예외 규칙이다
  6. `STOAV015 attribute equals data-fetch` 는 예외 규칙이다
  7. `STOAV015 method equals GET` 는 예외 규칙이다
  8. `STOAV015 attribute equals data-action` 는 예외 규칙이다
  9. `STOAV015 method differs from GET` 는 예외 규칙이다
  10. `STOAV015 input found is false` 면 `STOAV015 required field absent` 무효다
  11. `STOAV015 bare is true` 면 `STOAV015 required field absent` 무효다
  12. `STOAV015 event property equals missing` 면 `STOAV015 bare is true` 무효다
  13. `STOAV015 attribute absent from data-fetch,data-action` 면 `STOAV015 required field absent` 무효다
  14. `STOAV015 attribute equals data-fetch` 면 `STOAV015 required field absent` 무효다
  15. `STOAV015 method equals GET` 면 `STOAV015 attribute equals data-fetch` 무효다
  16. `STOAV015 attribute equals data-action` 면 `STOAV015 required field absent` 무효다
  17. `STOAV015 method differs from GET` 면 `STOAV015 attribute equals data-action` 무효다
