# TGMOV-001

yongol/model do calls a function that is the name of no model query of any database

## tango:Subject

- this document is `TGMOV001` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-001 no matching query` uses `expression`.`IsNotTrue` with {value: ctx["queryFound"]}
- `TGMOV-001 not model` uses `expression`.`IsNotTrue` with {value: ctx["model"]}

## tango:Cases

- in case of `TGMOV-001`
  1. `TGMOV-001 no matching query` is a general rule
  2. `TGMOV-001 not model` is an except rule
  3. don't `TGMOV-001 no matching query` when `TGMOV-001 not model`
