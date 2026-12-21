# TGMOV-002

yongol/model do passes an argument that matches no parameter of the query

## tango:Subject

- this document is `TGMOV002` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-002 argument outside parameters` uses `expression`.`IsNotIn` with {value: ctx["argument"], list: ctx["parameters"]}
- `TGMOV-002 positional above 0` uses `expression`.`IsGreaterThan` with {value: ctx["positional"], target: 0}
- `TGMOV-002 named equals 1` uses `expression`.`Equals` with {value: ctx["named"], target: 1}
- `TGMOV-002 command in copyfrom or batchexec or batchmany or batchone` uses `expression`.`IsIn` with {value: ctx["command"], list: "copyfrom,batchexec,batchmany,batchone"}

## tango:Cases

- in case of `TGMOV-002`
  1. `TGMOV-002 argument outside parameters` is a general rule
  2. `TGMOV-002 positional above 0` is an except rule
  3. `TGMOV-002 named equals 1` is an except rule
  4. `TGMOV-002 command in copyfrom or batchexec or batchmany or batchone` is an except rule
  5. don't `TGMOV-002 argument outside parameters` when `TGMOV-002 positional above 0`
  6. don't `TGMOV-002 argument outside parameters` when `TGMOV-002 named equals 1`
  7. don't `TGMOV-002 argument outside parameters` when `TGMOV-002 command in copyfrom or batchexec or batchmany or batchone`
