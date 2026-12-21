# HUOAV-002

Hurl expects a status that the called OpenAPI operation does not declare

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV002 response found is true` 는 {value: 맥락["responseFound"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAV002 operation found is false` 는 {value: 맥락["operationFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV002 status any is true` 는 {value: 맥락["statusAny"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAV002 declared response is true` 는 {value: 맥락["declaredResponse"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-002` 의 경우에
  1. `HUOAV002 response found is true` 는 일반 규칙이다
  2. `HUOAV002 operation found is false` 는 예외 규칙이다
  3. `HUOAV002 status any is true` 는 예외 규칙이다
  4. `HUOAV002 declared response is true` 는 예외 규칙이다
  5. `HUOAV002 operation found is false` 면 `HUOAV002 response found is true` 무효다
  6. `HUOAV002 status any is true` 면 `HUOAV002 response found is true` 무효다
  7. `HUOAV002 declared response is true` 면 `HUOAV002 response found is true` 무효다
