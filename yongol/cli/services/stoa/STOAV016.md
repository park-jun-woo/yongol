# STOAV-016

bare data-in of an action sends an event field that the request body of its OpenAPI operation does not have

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV016` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV016 body property equals missing` 는 {value: 맥락["bodyPropertyMissing"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV016 body found is false` 는 {value: 맥락["bodyFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV016 event found is false` 는 {value: 맥락["eventFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV016 attribute absent from data-fetch,data-action` 는 {value: 맥락["attribute"], list: "data-fetch,data-action"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV016 attribute equals data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV016 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV016 attribute equals data-action` 는 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV016 method differs from GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `STOAV-016` 의 경우에
  1. `STOAV016 body property equals missing` 는 일반 규칙이다
  2. `STOAV016 body found is false` 는 예외 규칙이다
  3. `STOAV016 event found is false` 는 예외 규칙이다
  4. `STOAV016 attribute absent from data-fetch,data-action` 는 예외 규칙이다
  5. `STOAV016 attribute equals data-fetch` 는 예외 규칙이다
  6. `STOAV016 method equals GET` 는 예외 규칙이다
  7. `STOAV016 attribute equals data-action` 는 예외 규칙이다
  8. `STOAV016 method differs from GET` 는 예외 규칙이다
  9. `STOAV016 body found is false` 면 `STOAV016 body property equals missing` 무효다
  10. `STOAV016 event found is false` 면 `STOAV016 body property equals missing` 무효다
  11. `STOAV016 attribute absent from data-fetch,data-action` 면 `STOAV016 body property equals missing` 무효다
  12. `STOAV016 attribute equals data-fetch` 면 `STOAV016 body property equals missing` 무효다
  13. `STOAV016 method equals GET` 면 `STOAV016 attribute equals data-fetch` 무효다
  14. `STOAV016 attribute equals data-action` 면 `STOAV016 body property equals missing` 무효다
  15. `STOAV016 method differs from GET` 면 `STOAV016 attribute equals data-action` 무효다
