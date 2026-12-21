# HUOAV-006

Hurl jsonpath query reads a field that the expected response schema does not have

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAV006` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAV006 first missing step differs from -1` 은 {value: 맥락["firstMissingStep"], target: -1} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `HUOAV006 static path is false` 는 {value: 맥락["staticPath"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV006 rooted is false` 는 {value: 맥락["rooted"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `HUOAV006 response schema is false` 는 {value: 맥락["responseSchema"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAV-006` 의 경우에
  1. `HUOAV006 first missing step differs from -1` 은 일반 규칙이다
  2. `HUOAV006 static path is false` 는 예외 규칙이다
  3. `HUOAV006 rooted is false` 는 예외 규칙이다
  4. `HUOAV006 response schema is false` 는 예외 규칙이다
  5. `HUOAV006 static path is false` 면 `HUOAV006 first missing step differs from -1` 무효다
  6. `HUOAV006 rooted is false` 면 `HUOAV006 first missing step differs from -1` 무효다
  7. `HUOAV006 response schema is false` 면 `HUOAV006 first missing step differs from -1` 무효다
