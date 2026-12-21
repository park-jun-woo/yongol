# TGMOV-005

yongol/model do writes an output of a :exec query, which returns nothing

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV005` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-005 outputs above 0` 은 {value: 맥락["outputs"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `TGMOV-005 command differs from exec` 는 {value: 맥락["command"], target: "exec"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-005` 의 경우에
  1. `TGMOV-005 outputs above 0` 은 일반 규칙이다
  2. `TGMOV-005 command differs from exec` 는 예외 규칙이다
  3. `TGMOV-005 command differs from exec` 면 `TGMOV-005 outputs above 0` 무효다
