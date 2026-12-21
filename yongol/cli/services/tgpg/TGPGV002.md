# TGPGV-002

transition "A → B" of a resource document names a state that the state column's CHECK (col IN (...)) does not allow

## tango:Subject

- this document is `TGPGV002` of `tgpg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGPGV-002 state outside allowedStates` uses `expression`.`IsNotIn` with {value: ctx["state"], list: ctx["allowedStates"]}
- `TGPGV-002 emptyColumn` uses `expression`.`IsEmpty` with {value: ctx["column"]}
- `TGPGV-002 not checkFound` uses `expression`.`IsNotTrue` with {value: ctx["checkFound"]}

## tango:Cases

- in case of `TGPGV-002`
  1. `TGPGV-002 state outside allowedStates` is a general rule
  2. `TGPGV-002 emptyColumn` is an except rule
  3. `TGPGV-002 not checkFound` is an except rule
  4. don't `TGPGV-002 state outside allowedStates` when `TGPGV-002 emptyColumn`
  5. don't `TGPGV-002 state outside allowedStates` when `TGPGV-002 not checkFound`
