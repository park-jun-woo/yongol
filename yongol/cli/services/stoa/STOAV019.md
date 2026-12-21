# STOAV-019

value type of a data-in entry of a component does not fit the prop type of its contract

## tango:Subject

- this document is `STOAV019` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV019 source kind absent from target kinds` uses `expression`.`IsNotIn` with {value: ctx["sourceKind"], list: ctx["targetKinds"]}
- `STOAV019 source known is false` uses `expression`.`IsNotTrue` with {value: ctx["sourceKnown"]}
- `STOAV019 target known is false` uses `expression`.`IsNotTrue` with {value: ctx["targetKnown"]}
- `STOAV019 source kind equals null` uses `expression`.`Equals` with {value: ctx["sourceKind"], target: "null"}
- `STOAV019 nullable is false` uses `expression`.`IsNotTrue` with {value: ctx["nullable"]}
- `STOAV019 source kind equals integer` uses `expression`.`Equals` with {value: ctx["sourceKind"], target: "integer"}
- `STOAV019 number allowed is false` uses `expression`.`IsNotTrue` with {value: ctx["numberAllowed"]}

## tango:Cases

- in case of `STOAV-019`
  1. `STOAV019 source kind absent from target kinds` is a general rule
  2. `STOAV019 source known is false` is an except rule
  3. `STOAV019 target known is false` is an except rule
  4. `STOAV019 source kind equals null` is an except rule
  5. `STOAV019 nullable is false` is an except rule
  6. `STOAV019 source kind equals integer` is an except rule
  7. `STOAV019 number allowed is false` is an except rule
  8. don't `STOAV019 source kind absent from target kinds` when `STOAV019 source known is false`
  9. don't `STOAV019 source kind absent from target kinds` when `STOAV019 target known is false`
  10. don't `STOAV019 source kind absent from target kinds` when `STOAV019 source kind equals null`
  11. don't `STOAV019 source kind equals null` when `STOAV019 nullable is false`
  12. don't `STOAV019 source kind absent from target kinds` when `STOAV019 source kind equals integer`
  13. don't `STOAV019 source kind equals integer` when `STOAV019 number allowed is false`
