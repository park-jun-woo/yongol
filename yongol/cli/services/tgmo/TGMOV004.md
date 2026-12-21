# TGMOV-004

yongol/model do on a one-parameter query passes other than exactly one argument

## tango:Subject

- this document is `TGMOV004` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-004 arguments differs from 1` uses `expression`.`NotEquals` with {value: ctx["arguments"], target: 1}
- `TGMOV-004 parameters differs from 1` uses `expression`.`NotEquals` with {value: ctx["parameters"], target: 1}
- `TGMOV-004 command in copyfrom or batchexec or batchmany or batchone` uses `expression`.`IsIn` with {value: ctx["command"], list: "copyfrom,batchexec,batchmany,batchone"}

## tango:Cases

- in case of `TGMOV-004`
  1. `TGMOV-004 arguments differs from 1` is a general rule
  2. `TGMOV-004 parameters differs from 1` is an except rule
  3. `TGMOV-004 command in copyfrom or batchexec or batchmany or batchone` is an except rule
  4. don't `TGMOV-004 arguments differs from 1` when `TGMOV-004 parameters differs from 1`
  5. don't `TGMOV-004 arguments differs from 1` when `TGMOV-004 command in copyfrom or batchexec or batchmany or batchone`
