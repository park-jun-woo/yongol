# OAPGL-001

success response returns an entity inline instead of a $ref to its schema

## tangdown:주제

- 이 문서는 `oapg` 의 `OAPGL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAPGL-001 inline` 는 {value: 맥락["inline"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGL-001 shapeCount above 1` 은 {value: 맥락["shapeCount"], target: 1} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `OAPGL-001` 의 경우에
  1. `OAPGL-001 inline` 는 일반 규칙이다
  2. `OAPGL-001 shapeCount above 1` 은 예외 규칙이다
  3. `OAPGL-001 shapeCount above 1` 이면 `OAPGL-001 inline` 무효다
