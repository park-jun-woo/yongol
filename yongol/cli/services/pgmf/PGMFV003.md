# PGMFV-003

claim type does not fit the type of its user_table column (uuid UUID, string TEXT/VARCHAR, int64 BIGINT, int32 INTEGER, bool BOOLEAN, []string TEXT[])

## tango:Subject

- this document is `PGMFV003` of `pgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `PGMFV003 claim type absent from column types` uses `expression`.`IsNotIn` with {value: ctx["claimType"], list: ctx["columnTypes"]}
- `PGMFV003 column types is empty` uses `expression`.`Equals` with {value: ctx["columnCount"], target: 0}
- `PGMFV003 claim type absent from uuid,string,int32,int64,bool,[]string` uses `expression`.`IsNotIn` with {value: ctx["claimType"], list: "uuid,string,int32,int64,bool,[]string"}

## tango:Cases

- in case of `PGMFV-003`
  1. `PGMFV003 claim type absent from column types` is a general rule
  2. `PGMFV003 column types is empty` is an except rule
  3. `PGMFV003 claim type absent from uuid,string,int32,int64,bool,[]string` is an except rule
  4. don't `PGMFV003 claim type absent from column types` when `PGMFV003 column types is empty`
  5. don't `PGMFV003 claim type absent from column types` when `PGMFV003 claim type absent from uuid,string,int32,int64,bool,[]string`
