# OAPGV-004

string property of a VARCHAR(n)/CHAR(n) column declares no maxLength or one above n

## tangdown:주제

- 이 문서는 `oapg` 의 `OAPGV004` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAPGV-004 string column` 는 {value: 맥락["columnKind"], target: "string"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OAPGV-004 unbounded` 는 {value: 맥락["length"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OAPGV-004 array` 는 {value: 맥락["arrayDims"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `OAPGV-004 other property` 는 {value: 맥락["propertyType"], target: "string"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OAPGV-004 within limit` 는 {value: 맥락["maxLength"], target: 맥락["length"]} 을 기준으로 하는 `expression`.`IsAtMost` 쓰는 규칙이다
- `OAPGV-004 limit omitted` 는 {value: 맥락["specified"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `OAPGV-004` 의 경우에
  1. `OAPGV-004 string column` 는 일반 규칙이다
  2. `OAPGV-004 unbounded` 는 예외 규칙이다
  3. `OAPGV-004 array` 는 예외 규칙이다
  4. `OAPGV-004 other property` 는 예외 규칙이다
  5. `OAPGV-004 within limit` 는 예외 규칙이다
  6. `OAPGV-004 limit omitted` 는 예외 규칙이다
  7. `OAPGV-004 unbounded` 면 `OAPGV-004 string column` 무효다
  8. `OAPGV-004 array` 면 `OAPGV-004 string column` 무효다
  9. `OAPGV-004 other property` 면 `OAPGV-004 string column` 무효다
  10. `OAPGV-004 within limit` 면 `OAPGV-004 string column` 무효다
  11. `OAPGV-004 limit omitted` 면 `OAPGV-004 within limit` 무효다
