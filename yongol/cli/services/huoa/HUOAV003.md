# HUOAV-003

Hurl JSON request body has a top-level key that the operation's request schema does not declare

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV003 unknown property` 는 {value: 맥락["propertyFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV003 status class equals 4` 는 {value: 맥락["statusClass"], target: 4} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `HUOAV003 closed is false` 는 {value: 맥락["closed"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV003 template key` 는 {value: 맥락["literal"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-003` 의 경우에
  1. `HUOAV003 unknown property` 는 일반 규칙이다
  2. `HUOAV003 status class equals 4` 는 예외 규칙이다
  3. `HUOAV003 closed is false` 는 예외 규칙이다
  4. `HUOAV003 template key` 는 예외 규칙이다
  5. `HUOAV003 status class equals 4` 면 `HUOAV003 unknown property` 무효다
  6. `HUOAV003 closed is false` 면 `HUOAV003 unknown property` 무효다
  7. `HUOAV003 template key` 면 `HUOAV003 unknown property` 무효다
