# OAPGV-006

one entity is returned by success responses in different shapes ($ref vs inline, or different inline keys)

## tango:주제

- 이 문서는 `oapg` 의 `OAPGV006` 이다

## tango:참조

- `expression` 는 `tangostd/expression` 에서 참조한다

## tango:규칙

- `OAPGV-006 shapeCount above 1` 은 {value: 맥락["shapeCount"], target: 1} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다

## tango:사안

- `OAPGV-006` 의 경우에
  1. `OAPGV-006 shapeCount above 1` 은 일반 규칙이다
