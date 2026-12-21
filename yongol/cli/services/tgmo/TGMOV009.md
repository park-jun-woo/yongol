# TGMOV-009

result of a :one or :execrows yongol/model do is judged by no later rejection

## tango:Subject

- this document is `TGMOV009` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-009 not judged` uses `expression`.`IsNotTrue` with {value: ctx["judged"]}
- `TGMOV-009 command outside one or execrows` uses `expression`.`IsNotIn` with {value: ctx["command"], list: "one,execrows"}
- `TGMOV-009 not outputBound` uses `expression`.`IsNotTrue` with {value: ctx["outputBound"]}
- `TGMOV-009 alwaysOneRow` uses `expression`.`IsTrue` with {value: ctx["alwaysOneRow"]}

## tango:Cases

- in case of `TGMOV-009`
  1. `TGMOV-009 not judged` is a general rule
  2. `TGMOV-009 command outside one or execrows` is an except rule
  3. `TGMOV-009 not outputBound` is an except rule
  4. `TGMOV-009 alwaysOneRow` is an except rule
  5. don't `TGMOV-009 not judged` when `TGMOV-009 command outside one or execrows`
  6. don't `TGMOV-009 not judged` when `TGMOV-009 not outputBound`
  7. don't `TGMOV-009 not judged` when `TGMOV-009 alwaysOneRow`
