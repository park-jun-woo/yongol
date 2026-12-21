# HUOAV-004

Hurl sends no body to an operation whose request body is required, yet expects a 2xx status

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV004` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV004 required body is true` 는 {value: 맥락["requiredBody"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAV004 status class differs from 2` 는 {value: 맥락["statusClass"], target: 2} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `HUOAV004 operation found is false` 는 {value: 맥락["operationFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV004 request body is true` 는 {value: 맥락["requestBody"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-004` 의 경우에
  1. `HUOAV004 required body is true` 는 일반 규칙이다
  2. `HUOAV004 status class differs from 2` 는 예외 규칙이다
  3. `HUOAV004 operation found is false` 는 예외 규칙이다
  4. `HUOAV004 request body is true` 는 예외 규칙이다
  5. `HUOAV004 status class differs from 2` 면 `HUOAV004 required body is true` 무효다
  6. `HUOAV004 operation found is false` 면 `HUOAV004 required body is true` 무효다
  7. `HUOAV004 request body is true` 면 `HUOAV004 required body is true` 무효다
