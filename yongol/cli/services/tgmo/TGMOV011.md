# TGMOV-011

flow document judges transition "A → B" of a resource table, but a yongol/model do sets that table's state column to a string literal other than B

## tango:Subject

- this document is `TGMOV011` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-011 literal outside destinations` uses `expression`.`IsNotIn` with {value: ctx["literal"], list: ctx["destinations"]}
- `TGMOV-011 not stringLiteral` uses `expression`.`IsNotTrue` with {value: ctx["stringLiteral"]}
- `TGMOV-011 parameter outside stateParameters` uses `expression`.`IsNotIn` with {value: ctx["parameter"], list: ctx["stateParameters"]}
- `TGMOV-011 emptyColumn` uses `expression`.`IsEmpty` with {value: ctx["column"]}
- `TGMOV-011 no parameter` uses `expression`.`IsNotTrue` with {value: ctx["parameterFound"]}

## tango:Cases

- in case of `TGMOV-011`
  1. `TGMOV-011 literal outside destinations` is a general rule
  2. `TGMOV-011 not stringLiteral` is an except rule
  3. `TGMOV-011 parameter outside stateParameters` is an except rule
  4. `TGMOV-011 emptyColumn` is an except rule
  5. `TGMOV-011 no parameter` is an except rule
  6. don't `TGMOV-011 literal outside destinations` when `TGMOV-011 not stringLiteral`
  7. don't `TGMOV-011 literal outside destinations` when `TGMOV-011 parameter outside stateParameters`
  8. don't `TGMOV-011 literal outside destinations` when `TGMOV-011 emptyColumn`
  9. don't `TGMOV-011 literal outside destinations` when `TGMOV-011 no parameter`
