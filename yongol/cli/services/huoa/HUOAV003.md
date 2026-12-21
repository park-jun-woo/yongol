# HUOAV-003

Hurl JSON request body has a top-level key that the operation's request schema does not declare

## tango:Subject

- this document is `HUOAV003` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV003 unknown property` uses `expression`.`IsNotTrue` with {value: ctx["propertyFound"]}
- `HUOAV003 status class equals 4` uses `expression`.`Equals` with {value: ctx["statusClass"], target: 4}
- `HUOAV003 closed is false` uses `expression`.`IsNotTrue` with {value: ctx["closed"]}
- `HUOAV003 template key` uses `expression`.`IsNotTrue` with {value: ctx["literal"]}

## tango:Cases

- in case of `HUOAV-003`
  1. `HUOAV003 unknown property` is a general rule
  2. `HUOAV003 status class equals 4` is an except rule
  3. `HUOAV003 closed is false` is an except rule
  4. `HUOAV003 template key` is an except rule
  5. don't `HUOAV003 unknown property` when `HUOAV003 status class equals 4`
  6. don't `HUOAV003 unknown property` when `HUOAV003 closed is false`
  7. don't `HUOAV003 unknown property` when `HUOAV003 template key`
