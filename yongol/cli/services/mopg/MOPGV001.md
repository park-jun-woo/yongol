# MOPGV-001

model query names a table that no CREATE TABLE of its database defines

## tango:Subject

- this document is `MOPGV001` of `mopg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `MOPGV-001 table outside tables` uses `expression`.`IsNotIn` with {value: ctx["table"], list: ctx["tables"]}
- `MOPGV-001 cte` uses `expression`.`IsTrue` with {value: ctx["cte"]}
- `MOPGV-001 catalog` uses `expression`.`IsTrue` with {value: ctx["catalog"]}

## tango:Cases

- in case of `MOPGV-001`
  1. `MOPGV-001 table outside tables` is a general rule
  2. `MOPGV-001 cte` is an except rule
  3. `MOPGV-001 catalog` is an except rule
  4. don't `MOPGV-001 table outside tables` when `MOPGV-001 cte`
  5. don't `MOPGV-001 table outside tables` when `MOPGV-001 catalog`
