# TGPGV-003

resource document reads 맥락["<row key>"]["<column>"] where the row key is a DDL table's and the column is not a column of it

## tango:Subject

- this document is `TGPGV003` of `tgpg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGPGV-003 column outside columns` uses `expression`.`IsNotIn` with {value: ctx["column"], list: ctx["columns"]}
- `TGPGV-003 steps below 2` uses `expression`.`IsLessThan` with {value: ctx["steps"], target: 2}
- `TGPGV-003 not tableFound` uses `expression`.`IsNotTrue` with {value: ctx["tableFound"]}

## tango:Cases

- in case of `TGPGV-003`
  1. `TGPGV-003 column outside columns` is a general rule
  2. `TGPGV-003 steps below 2` is an except rule
  3. `TGPGV-003 not tableFound` is an except rule
  4. don't `TGPGV-003 column outside columns` when `TGPGV-003 steps below 2`
  5. don't `TGPGV-003 column outside columns` when `TGPGV-003 not tableFound`
