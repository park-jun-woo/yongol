# OAPGV-001

OpenAPI schema property's type/format does not match the DDL column it names (TIMESTAMPTZ string/date-time, DATE string/date, UUID string/uuid, BIGINT integer/int64, ...)

## tangdown:주제

- 이 문서는 `oapg` 의 `OAPGV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAPGV-001 mapped column` 는 {value: 맥락["mapped"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGV-001 unknown property type` 는 {value: 맥락["actual"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `OAPGV-001 matching type` 는 {value: 맥락["actual"], target: 맥락["expected"]} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OAPGV-001 wrong format` 는 {value: 맥락["format"], target: 맥락["requiredFormat"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OAPGV-001 unconstrained format` 는 {value: 맥락["requiredFormat"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `OAPGV-001 date on text` 는 {value: 맥락["format"], list: "date,date-time"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `OAPGV-001 not text` 는 {value: 맥락["text"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `OAPGV-001 json on text` 는 {value: 맥락["actual"], list: "array,object"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `OAPGV-001` 의 경우에
  1. `OAPGV-001 mapped column` 는 일반 규칙이다
  2. `OAPGV-001 unknown property type` 는 예외 규칙이다
  3. `OAPGV-001 matching type` 는 예외 규칙이다
  4. `OAPGV-001 wrong format` 는 예외 규칙이다
  5. `OAPGV-001 unconstrained format` 는 예외 규칙이다
  6. `OAPGV-001 date on text` 는 예외 규칙이다
  7. `OAPGV-001 not text` 는 예외 규칙이다
  8. `OAPGV-001 json on text` 는 예외 규칙이다
  9. `OAPGV-001 unknown property type` 면 `OAPGV-001 mapped column` 무효다
  10. `OAPGV-001 matching type` 면 `OAPGV-001 mapped column` 무효다
  11. `OAPGV-001 wrong format` 면 `OAPGV-001 matching type` 무효다
  12. `OAPGV-001 unconstrained format` 면 `OAPGV-001 wrong format` 무효다
  13. `OAPGV-001 date on text` 면 `OAPGV-001 matching type` 무효다
  14. `OAPGV-001 not text` 면 `OAPGV-001 date on text` 무효다
  15. `OAPGV-001 json on text` 면 `OAPGV-001 mapped column` 무효다
  16. `OAPGV-001 not text` 면 `OAPGV-001 json on text` 무효다
  17. `OAPGV-001 date on text` 면 `OAPGV-001 json on text` 무효다
