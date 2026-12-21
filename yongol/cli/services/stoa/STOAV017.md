# STOAV-017

data-out of a fetch or action names a result that the 2xx response body of its OpenAPI operation does not have

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV017` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV017 output reported is true` 는 {value: 맥락["outputReported"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV017 body found is true` 는 {value: 맥락["bodyFound"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV017 response property equals missing` 는 {value: 맥락["responsePropertyMissing"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV017 output name is empty` 는 {value: 맥락["outputName"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `STOAV017 body found is false` 는 {value: 맥락["bodyFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV017 attribute absent from data-fetch,data-action` 는 {value: 맥락["attribute"], list: "data-fetch,data-action"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV017 attribute equals data-fetch` 는 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV017 method equals GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV017 attribute equals data-action` 는 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV017 method differs from GET` 는 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `STOAV-017` 의 경우에
  1. `STOAV017 output reported is true` 는 일반 규칙이다
  2. `STOAV017 body found is true` 는 예외 규칙이다
  3. `STOAV017 response property equals missing` 는 예외 규칙이다
  4. `STOAV017 output name is empty` 는 예외 규칙이다
  5. `STOAV017 body found is false` 는 예외 규칙이다
  6. `STOAV017 attribute absent from data-fetch,data-action` 는 예외 규칙이다
  7. `STOAV017 attribute equals data-fetch` 는 예외 규칙이다
  8. `STOAV017 method equals GET` 는 예외 규칙이다
  9. `STOAV017 attribute equals data-action` 는 예외 규칙이다
  10. `STOAV017 method differs from GET` 는 예외 규칙이다
  11. `STOAV017 body found is true` 면 `STOAV017 output reported is true` 무효다
  12. `STOAV017 response property equals missing` 면 `STOAV017 body found is true` 무효다
  13. `STOAV017 output name is empty` 면 `STOAV017 output reported is true` 무효다
  14. `STOAV017 body found is false` 면 `STOAV017 output name is empty` 무효다
  15. `STOAV017 attribute absent from data-fetch,data-action` 면 `STOAV017 output reported is true` 무효다
  16. `STOAV017 attribute equals data-fetch` 면 `STOAV017 output reported is true` 무효다
  17. `STOAV017 method equals GET` 면 `STOAV017 attribute equals data-fetch` 무효다
  18. `STOAV017 attribute equals data-action` 면 `STOAV017 output reported is true` 무효다
  19. `STOAV017 method differs from GET` 면 `STOAV017 attribute equals data-action` 무효다
