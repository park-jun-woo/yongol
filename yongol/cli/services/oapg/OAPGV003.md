# OAPGV-003

property of a table-named OpenAPI schema is no column of that table

## tango:주제

- 이 문서는 `oapg` 의 `OAPGV003` 이다

## tango:참조

- `expression` 는 `tangostd/expression` 에서 참조한다

## tango:규칙

- `OAPGV-003 property outside columns` 는 {value: 맥락["property"], list: 맥락["columns"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다

## tango:사안

- `OAPGV-003` 의 경우에
  1. `OAPGV-003 property outside columns` 는 일반 규칙이다
