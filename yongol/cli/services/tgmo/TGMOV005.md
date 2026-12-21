# TGMOV-005

yongol/model do writes an output of a :exec query, which returns nothing

## tango:Subject

- this document is `TGMOV005` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-005 outputs above 0` uses `expression`.`IsGreaterThan` with {value: ctx["outputs"], target: 0}
- `TGMOV-005 command differs from exec` uses `expression`.`NotEquals` with {value: ctx["command"], target: "exec"}

## tango:Cases

- in case of `TGMOV-005`
  1. `TGMOV-005 outputs above 0` is a general rule
  2. `TGMOV-005 command differs from exec` is an except rule
  3. don't `TGMOV-005 outputs above 0` when `TGMOV-005 command differs from exec`
