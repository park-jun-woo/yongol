# OATGV-002

response do of an operation document writes a body key that is no property of the response schema it answers with

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGV-002 key outside properties` 는 {value: 맥락["key"], list: 맥락["properties"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `OATGV-002 not closed` 는 {value: 맥락["closed"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `OATGV-002` 의 경우에
  1. `OATGV-002 key outside properties` 는 일반 규칙이다
  2. `OATGV-002 not closed` 는 예외 규칙이다
  3. `OATGV-002 not closed` 면 `OATGV-002 key outside properties` 무효다
