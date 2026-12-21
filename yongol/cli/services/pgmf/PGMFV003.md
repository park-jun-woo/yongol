# PGMFV-003

claim type does not fit the type of its user_table column (uuid UUID, string TEXT/VARCHAR, int64 BIGINT, int32 INTEGER, bool BOOLEAN, []string TEXT[])

## tangdown:주제

- 이 문서는 `pgmf` 의 `PGMFV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `PGMFV003 claim type absent from column types` 는 {value: 맥락["claimType"], list: 맥락["columnTypes"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `PGMFV003 column types is empty` 는 {value: 맥락["columnCount"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `PGMFV003 claim type absent from uuid,string,int32,int64,bool,[]string` 는 {value: 맥락["claimType"], list: "uuid,string,int32,int64,bool,[]string"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다

## tangdown:사안

- `PGMFV-003` 의 경우에
  1. `PGMFV003 claim type absent from column types` 는 일반 규칙이다
  2. `PGMFV003 column types is empty` 는 예외 규칙이다
  3. `PGMFV003 claim type absent from uuid,string,int32,int64,bool,[]string` 는 예외 규칙이다
  4. `PGMFV003 column types is empty` 면 `PGMFV003 claim type absent from column types` 무효다
  5. `PGMFV003 claim type absent from uuid,string,int32,int64,bool,[]string` 면 `PGMFV003 claim type absent from column types` 무효다
