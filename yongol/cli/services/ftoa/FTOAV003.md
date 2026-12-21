# FTOAV-003

features op public flag disagrees with the effective security of its OpenAPI operation

## tango:Subject

- this document is `FTOAV003` of `ftoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTOAV003 public differs from anonymous` uses `expression`.`NotEquals` with {value: ctx["public"], target: ctx["anonymous"]}
- `FTOAV003 api id is empty` uses `expression`.`IsEmpty` with {value: ctx["apiID"]}
- `FTOAV003 feature found is false` uses `expression`.`IsNotTrue` with {value: ctx["featureFound"]}

## tango:Cases

- in case of `FTOAV-003`
  1. `FTOAV003 public differs from anonymous` is a general rule
  2. `FTOAV003 api id is empty` is an except rule
  3. `FTOAV003 feature found is false` is an except rule
  4. don't `FTOAV003 public differs from anonymous` when `FTOAV003 api id is empty`
  5. don't `FTOAV003 public differs from anonymous` when `FTOAV003 feature found is false`
