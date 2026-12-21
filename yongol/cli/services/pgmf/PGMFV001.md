# PGMFV-001

backend.auth.user_table names no DDL table of any database

## tango:Subject

- this document is `PGMFV001` of `pgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `PGMFV001 user table absent` uses `expression`.`IsNotTrue` with {value: ctx["tableFound"]}
- `PGMFV001 user table is empty` uses `expression`.`IsEmpty` with {value: ctx["userTable"]}

## tango:Cases

- in case of `PGMFV-001`
  1. `PGMFV001 user table absent` is a general rule
  2. `PGMFV001 user table is empty` is an except rule
  3. don't `PGMFV001 user table absent` when `PGMFV001 user table is empty`
