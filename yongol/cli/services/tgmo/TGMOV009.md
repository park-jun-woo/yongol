# TGMOV-009

result of a :one or :execrows yongol/model do is judged by no later rejection

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV009` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-009 not judged` 는 {value: 맥락["judged"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `TGMOV-009 command outside one or execrows` 는 {value: 맥락["command"], list: "one,execrows"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `TGMOV-009 not outputBound` 는 {value: 맥락["outputBound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `TGMOV-009 alwaysOneRow` 는 {value: 맥락["alwaysOneRow"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-009` 의 경우에
  1. `TGMOV-009 not judged` 는 일반 규칙이다
  2. `TGMOV-009 command outside one or execrows` 는 예외 규칙이다
  3. `TGMOV-009 not outputBound` 는 예외 규칙이다
  4. `TGMOV-009 alwaysOneRow` 는 예외 규칙이다
  5. `TGMOV-009 command outside one or execrows` 면 `TGMOV-009 not judged` 무효다
  6. `TGMOV-009 not outputBound` 면 `TGMOV-009 not judged` 무효다
  7. `TGMOV-009 alwaysOneRow` 면 `TGMOV-009 not judged` 무효다
