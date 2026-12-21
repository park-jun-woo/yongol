# TGMOV-003

yongol/model do supplies no argument for a parameter of the query

## tango:Subject

- this document is `TGMOV003` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-003 parameter outside arguments` uses `expression`.`IsNotIn` with {value: ctx["parameter"], list: ctx["arguments"]}
- `TGMOV-003 positional above 0` uses `expression`.`IsGreaterThan` with {value: ctx["positional"], target: 0}
- `TGMOV-003 named below 2` uses `expression`.`IsLessThan` with {value: ctx["named"], target: 2}
- `TGMOV-003 nullable` uses `expression`.`IsTrue` with {value: ctx["nullable"]}
- `TGMOV-003 command in copyfrom or batchexec or batchmany or batchone` uses `expression`.`IsIn` with {value: ctx["command"], list: "copyfrom,batchexec,batchmany,batchone"}

## tango:Cases

- in case of `TGMOV-003`
  1. `TGMOV-003 parameter outside arguments` is a general rule
  2. `TGMOV-003 positional above 0` is an except rule
  3. `TGMOV-003 named below 2` is an except rule
  4. `TGMOV-003 nullable` is an except rule
  5. `TGMOV-003 command in copyfrom or batchexec or batchmany or batchone` is an except rule
  6. don't `TGMOV-003 parameter outside arguments` when `TGMOV-003 positional above 0`
  7. don't `TGMOV-003 parameter outside arguments` when `TGMOV-003 named below 2`
  8. don't `TGMOV-003 parameter outside arguments` when `TGMOV-003 nullable`
  9. don't `TGMOV-003 parameter outside arguments` when `TGMOV-003 command in copyfrom or batchexec or batchmany or batchone`
