# HUOAV-005

Hurl JSON request body leaves out a property the request schema requires, yet expects a 2xx status

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV005` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV005 required key missing` 는 {value: 맥락["keyFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV005 status class differs from 2` 는 {value: 맥락["statusClass"], target: 2} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `HUOAV005 keys unknown` 는 {value: 맥락["keysKnown"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-005` 의 경우에
  1. `HUOAV005 required key missing` 는 일반 규칙이다
  2. `HUOAV005 status class differs from 2` 는 예외 규칙이다
  3. `HUOAV005 keys unknown` 는 예외 규칙이다
  4. `HUOAV005 status class differs from 2` 면 `HUOAV005 required key missing` 무효다
  5. `HUOAV005 keys unknown` 면 `HUOAV005 required key missing` 무효다
