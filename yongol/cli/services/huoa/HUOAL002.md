# HUOAL-002

a Hurl request calls a protected operation without a credential and without an earlier sign-in in its file

## tangdown:주제

- 이 문서는 `huoa` 의 `HUOAL002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `HUOAL002 protected is true` 는 {value: 맥락["protected"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAL002 status equals 401` 은 {value: 맥락["status"], target: 401} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `HUOAL002 status any is true` 는 {value: 맥락["statusAny"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAL002 credential is true` 는 {value: 맥락["credential"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAL002 signed in is true` 는 {value: 맥락["signedIn"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `HUOAL002 bearer is true` 는 {value: 맥락["bearer"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `HUOAL-002` 의 경우에
  1. `HUOAL002 protected is true` 는 일반 규칙이다
  2. `HUOAL002 status equals 401` 은 예외 규칙이다
  3. `HUOAL002 status any is true` 는 예외 규칙이다
  4. `HUOAL002 credential is true` 는 예외 규칙이다
  5. `HUOAL002 signed in is true` 는 예외 규칙이다
  6. `HUOAL002 bearer is true` 는 예외 규칙이다
  7. `HUOAL002 status equals 401` 이면 `HUOAL002 protected is true` 무효다
  8. `HUOAL002 status any is true` 면 `HUOAL002 status equals 401` 무효다
  9. `HUOAL002 credential is true` 면 `HUOAL002 protected is true` 무효다
  10. `HUOAL002 signed in is true` 면 `HUOAL002 protected is true` 무효다
  11. `HUOAL002 bearer is true` 면 `HUOAL002 signed in is true` 무효다
