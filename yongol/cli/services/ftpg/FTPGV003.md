# FTPGV-003

initial (first) state of a features table is not the DEFAULT of its DDL state column

## tango:Subject

- this document is `FTPGV003` of `ftpg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTPGV003 state column is true` uses `expression`.`IsTrue` with {value: ctx["stateColumn"]}
- `FTPGV003 no states` uses `expression`.`Equals` with {value: ctx["stateCount"], target: 0}
- `FTPGV003 default value equals first state` uses `expression`.`Equals` with {value: ctx["defaultValue"], target: ctx["firstState"]}
- `FTPGV003 literal is false` uses `expression`.`IsNotTrue` with {value: ctx["literal"]}
- `FTPGV003 has default is false` uses `expression`.`IsNotTrue` with {value: ctx["hasDefault"]}

## tango:Cases

- in case of `FTPGV-003`
  1. `FTPGV003 state column is true` is a general rule
  2. `FTPGV003 no states` is an except rule
  3. `FTPGV003 default value equals first state` is an except rule
  4. `FTPGV003 literal is false` is an except rule
  5. `FTPGV003 has default is false` is an except rule
  6. don't `FTPGV003 state column is true` when `FTPGV003 no states`
  7. don't `FTPGV003 state column is true` when `FTPGV003 default value equals first state`
  8. don't `FTPGV003 default value equals first state` when `FTPGV003 literal is false`
  9. don't `FTPGV003 default value equals first state` when `FTPGV003 has default is false`
