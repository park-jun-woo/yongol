# TGMOV-001

yongol/model do calls a function that is the name of no model query of any database

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-001 no matching query` 는 {value: 맥락["queryFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `TGMOV-001 not model` 는 {value: 맥락["model"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-001` 의 경우에
  1. `TGMOV-001 no matching query` 는 일반 규칙이다
  2. `TGMOV-001 not model` 는 예외 규칙이다
  3. `TGMOV-001 not model` 면 `TGMOV-001 no matching query` 무효다
