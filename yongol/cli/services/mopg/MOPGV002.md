# MOPGV-002

model query result column t.col (or an INSERT's RETURNING col) is not a column of that DDL table

## tango:Subject

- this document is `MOPGV002` of `mopg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `MOPGV-002 column outside columns` uses `expression`.`IsNotIn` with {value: ctx["column"], list: ctx["columns"]}
- `MOPGV-002 cte` uses `expression`.`IsTrue` with {value: ctx["cte"]}
- `MOPGV-002 not resolvedSource` uses `expression`.`IsNotTrue` with {value: ctx["resolvedSource"]}
- `MOPGV-002 not tableFound` uses `expression`.`IsNotTrue` with {value: ctx["tableFound"]}

## tango:Cases

- in case of `MOPGV-002`
  1. `MOPGV-002 column outside columns` is a general rule
  2. `MOPGV-002 cte` is an except rule
  3. `MOPGV-002 not resolvedSource` is an except rule
  4. `MOPGV-002 not tableFound` is an except rule
  5. don't `MOPGV-002 column outside columns` when `MOPGV-002 cte`
  6. don't `MOPGV-002 column outside columns` when `MOPGV-002 not resolvedSource`
  7. don't `MOPGV-002 column outside columns` when `MOPGV-002 not tableFound`
