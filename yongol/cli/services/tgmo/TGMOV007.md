# TGMOV-007

yongol/model do has no output, so the result of its query is dropped

## tango:Subject

- this document is `TGMOV007` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-007 outputs equals 0` uses `expression`.`Equals` with {value: ctx["outputs"], target: 0}
- `TGMOV-007 command in exec or batchexec or batchmany or batchone` uses `expression`.`IsIn` with {value: ctx["command"], list: "exec,batchexec,batchmany,batchone"}

## tango:Cases

- in case of `TGMOV-007`
  1. `TGMOV-007 outputs equals 0` is a general rule
  2. `TGMOV-007 command in exec or batchexec or batchmany or batchone` is an except rule
  3. don't `TGMOV-007 outputs equals 0` when `TGMOV-007 command in exec or batchexec or batchmany or batchone`
