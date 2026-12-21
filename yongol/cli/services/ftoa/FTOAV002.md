# FTOAV-002

OpenAPI operation has no operationId, or one that is not an op of the features catalog

## tangdown:주제

- 이 문서는 `ftoa` 의 `FTOAV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTOAV002 operation absent from catalog` 는 {value: 맥락["apiID"], list: 맥락["namedFeatureIDs"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다

## tangdown:사안

- `FTOAV-002` 의 경우에
  1. `FTOAV002 operation absent from catalog` 는 일반 규칙이다
