# MOPGL-002

DDL table is not named by any model query of its database

## tango:Subject

- this document is `MOPGL002` of `mopg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `MOPGL-002 table outside usedTables` uses `expression`.`IsNotIn` with {value: ctx["table"], list: ctx["usedTables"]}
- `MOPGL-002 archived` uses `expression`.`IsTrue` with {value: ctx["archived"]}
- `MOPGL-002 funcManaged` uses `expression`.`IsTrue` with {value: ctx["funcManaged"]}

## tango:Cases

- in case of `MOPGL-002`
  1. `MOPGL-002 table outside usedTables` is a general rule
  2. `MOPGL-002 archived` is an except rule
  3. `MOPGL-002 funcManaged` is an except rule
  4. don't `MOPGL-002 table outside usedTables` when `MOPGL-002 archived`
  5. don't `MOPGL-002 table outside usedTables` when `MOPGL-002 funcManaged`
