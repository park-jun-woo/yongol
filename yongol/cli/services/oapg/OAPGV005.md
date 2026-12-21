# OAPGV-005

property of a CHECK (col IN (...)) column declares no enum, or an enum with other values

Compare canonical JSON arrays of sorted distinct values. Omitted enums use the empty string.

## tango:주제

- 이 문서는 `oapg` 의 `OAPGV005` 이다

## tango:참조

- `expression` 는 `tangostd/expression` 에서 참조한다

## tango:규칙

- `OAPGV-005 different sets` 는 {value: 맥락["enum"], target: 맥락["checks"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tango:사안

- `OAPGV-005` 의 경우에
  1. `OAPGV-005 different sets` 는 일반 규칙이다
