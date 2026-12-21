# TGMOL-001

a yongol/model do's UPDATE sets a resource table's state column, but the flow document judges no transition case of that table

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOL-001 writes exceed SQL guarded writes` 는 {value: 맥락["writes"], target: 맥락["guarded"]} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `TGMOL-001 judged` 는 {value: 맥락["judged"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `TGMOL-001 not doCall` 는 {value: 맥락["doCall"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `TGMOL-001 emptyColumn` 는 {value: 맥락["column"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다

## tangdown:사안

- `TGMOL-001` 의 경우에
  1. `TGMOL-001 writes exceed SQL guarded writes` 는 일반 규칙이다
  2. `TGMOL-001 judged` 는 예외 규칙이다
  3. `TGMOL-001 not doCall` 는 예외 규칙이다
  4. `TGMOL-001 emptyColumn` 는 예외 규칙이다
  5. `TGMOL-001 judged` 면 `TGMOL-001 writes exceed SQL guarded writes` 무효다
  6. `TGMOL-001 not doCall` 면 `TGMOL-001 writes exceed SQL guarded writes` 무효다
  7. `TGMOL-001 emptyColumn` 면 `TGMOL-001 writes exceed SQL guarded writes` 무효다
