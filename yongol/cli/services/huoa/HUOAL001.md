# HUOAL-001

OpenAPI operation declares a status that no Hurl request to it expects

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAL001 status untested` 는 {value: 맥락["expected"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAL001 called is false` 는 {value: 맥락["called"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAL001 status length differs from 3` 은 {value: 맥락["statusLength"], target: 3} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `HUOAL001 numeric is false` 는 {value: 맥락["numeric"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAL001 status number at least 500` 은 {value: 맥락["statusNumber"], target: 500} 을 기준으로 하는 `expression`.`IsAtLeast` 쓰는 규칙이다

## tangdown:사안

- `HUOAL-001` 의 경우에
  1. `HUOAL001 status untested` 는 일반 규칙이다
  2. `HUOAL001 called is false` 는 예외 규칙이다
  3. `HUOAL001 status length differs from 3` 은 예외 규칙이다
  4. `HUOAL001 numeric is false` 는 예외 규칙이다
  5. `HUOAL001 status number at least 500` 은 예외 규칙이다
  6. `HUOAL001 called is false` 면 `HUOAL001 status untested` 무효다
  7. `HUOAL001 status length differs from 3` 이면 `HUOAL001 status untested` 무효다
  8. `HUOAL001 numeric is false` 면 `HUOAL001 status untested` 무효다
  9. `HUOAL001 status number at least 500` 이면 `HUOAL001 status untested` 무효다
