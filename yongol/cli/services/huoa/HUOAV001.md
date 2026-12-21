# HUOAV-001

Hurl request to {{host}} matches no OpenAPI operation (no route for its path, or no operation for its method)

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV001 operation found is false` 는 {value: 맥락["operationFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV001 status belongs to 404,405` 는 {value: 맥락["status"], list: "404,405"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `HUOAV001 status any is true` 는 {value: 맥락["statusAny"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-001` 의 경우에
  1. `HUOAV001 operation found is false` 는 일반 규칙이다
  2. `HUOAV001 status belongs to 404,405` 는 예외 규칙이다
  3. `HUOAV001 status any is true` 는 예외 규칙이다
  4. `HUOAV001 status belongs to 404,405` 면 `HUOAV001 operation found is false` 무효다
  5. `HUOAV001 status any is true` 면 `HUOAV001 status belongs to 404,405` 무효다
