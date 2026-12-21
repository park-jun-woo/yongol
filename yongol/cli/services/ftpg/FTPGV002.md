# FTPGV-002

features table B belongs_to A, but DDL table B has no foreign key referencing A

## tangdown:주제

- 이 문서는 `ftpg` 의 `FTPGV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTPGV002 foreign key absent` 는 {value: 맥락["foreignKeyFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `FTPGV002 child table absent` 는 {value: 맥락["childFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `FTPGV002 parent table absent` 는 {value: 맥락["parentFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `FTPGV-002` 의 경우에
  1. `FTPGV002 foreign key absent` 는 일반 규칙이다
  2. `FTPGV002 child table absent` 는 예외 규칙이다
  3. `FTPGV002 parent table absent` 는 예외 규칙이다
  4. `FTPGV002 child table absent` 면 `FTPGV002 foreign key absent` 무효다
  5. `FTPGV002 parent table absent` 면 `FTPGV002 foreign key absent` 무효다
