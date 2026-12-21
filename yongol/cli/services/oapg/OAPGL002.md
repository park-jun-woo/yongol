# OAPGL-002

column of a table is no property of the OpenAPI schema that names the table

## tangdown:주제

- 이 문서는 `oapg` 의 `OAPGL002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAPGL-002 column outside properties` 는 {value: 맥락["column"], list: 맥락["properties"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `OAPGL-002 sensitive` 는 {value: 맥락["sensitive"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGL-002 archived` 는 {value: 맥락["archived"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `OAPGL-002` 의 경우에
  1. `OAPGL-002 column outside properties` 는 일반 규칙이다
  2. `OAPGL-002 sensitive` 는 예외 규칙이다
  3. `OAPGL-002 archived` 는 예외 규칙이다
  4. `OAPGL-002 sensitive` 면 `OAPGL-002 column outside properties` 무효다
  5. `OAPGL-002 archived` 면 `OAPGL-002 column outside properties` 무효다
