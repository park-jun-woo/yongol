# TGMOV-006

flow document reads 맥락[key][field] where key holds a model query result that has no column field

## tango:Subject

- this document is `TGMOV006` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-006 key outside keys` uses `expression`.`IsNotIn` with {value: ctx["key"], list: ctx["keys"]}
- `TGMOV-006 steps below 2` uses `expression`.`IsLessThan` with {value: ctx["steps"], target: 2}
- `TGMOV-006 opaque` uses `expression`.`IsTrue` with {value: ctx["opaque"]}
- `TGMOV-006 not shapeFound` uses `expression`.`IsNotTrue` with {value: ctx["shapeFound"]}

## tango:Cases

- in case of `TGMOV-006`
  1. `TGMOV-006 key outside keys` is a general rule
  2. `TGMOV-006 steps below 2` is an except rule
  3. `TGMOV-006 opaque` is an except rule
  4. `TGMOV-006 not shapeFound` is an except rule
  5. don't `TGMOV-006 key outside keys` when `TGMOV-006 steps below 2`
  6. don't `TGMOV-006 key outside keys` when `TGMOV-006 opaque`
  7. don't `TGMOV-006 key outside keys` when `TGMOV-006 not shapeFound`
