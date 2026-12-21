# FTOAV-001

features op names an operationId that no OpenAPI operation of its app has

## tangdown:주제

- 이 문서는 `ftoa` 의 `FTOAV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTOAV001 operation absent from api` 는 {value: 맥락["apiFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `FTOAV001 operation id is empty` 는 {value: 맥락["operationID"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다

## tangdown:사안

- `FTOAV-001` 의 경우에
  1. `FTOAV001 operation absent from api` 는 일반 규칙이다
  2. `FTOAV001 operation id is empty` 는 예외 규칙이다
  3. `FTOAV001 operation id is empty` 면 `FTOAV001 operation absent from api` 무효다
