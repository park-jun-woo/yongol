# OATGV-006

response do of an operation document writes a value whose type (or string format) does not fit the response schema property it fills

For a literal, sourceFormats lists the formats it parses in. For a field it contains its declared format.

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGV006` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGV-006 known schema` 는 {value: 맥락["target"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `OATGV-006 unknown value` 는 {value: 맥락["source"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `OATGV-006 null` 는 {value: 맥락["source"], target: "null"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OATGV-006 same type` 는 {value: 맥락["source"], target: 맥락["target"]} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OATGV-006 format not available` 는 {value: 맥락["format"], list: 맥락["sourceFormats"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `OATGV-006 not textual` 는 {value: 맥락["target"], target: "string"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OATGV-006 untyped format` 는 {value: 맥락["format"], list: "date,date-time,uuid"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `OATGV-006 integer input` 는 {value: 맥락["source"], target: "integer"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OATGV-006 not number` 는 {value: 맥락["target"], target: "number"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `OATGV-006` 의 경우에
  1. `OATGV-006 known schema` 는 일반 규칙이다
  2. `OATGV-006 unknown value` 는 예외 규칙이다
  3. `OATGV-006 null` 는 예외 규칙이다
  4. `OATGV-006 same type` 는 예외 규칙이다
  5. `OATGV-006 format not available` 는 예외 규칙이다
  6. `OATGV-006 not textual` 는 예외 규칙이다
  7. `OATGV-006 untyped format` 는 예외 규칙이다
  8. `OATGV-006 integer input` 는 예외 규칙이다
  9. `OATGV-006 not number` 는 예외 규칙이다
  10. `OATGV-006 unknown value` 면 `OATGV-006 known schema` 무효다
  11. `OATGV-006 null` 면 `OATGV-006 known schema` 무효다
  12. `OATGV-006 same type` 면 `OATGV-006 known schema` 무효다
  13. `OATGV-006 format not available` 면 `OATGV-006 same type` 무효다
  14. `OATGV-006 not textual` 면 `OATGV-006 format not available` 무효다
  15. `OATGV-006 untyped format` 면 `OATGV-006 format not available` 무효다
  16. `OATGV-006 integer input` 면 `OATGV-006 known schema` 무효다
  17. `OATGV-006 not number` 면 `OATGV-006 integer input` 무효다
