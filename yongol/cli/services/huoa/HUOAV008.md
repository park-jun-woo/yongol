# HUOAV-008

the app has OpenAPI operations and .hurl tests but no tests/smoke.hurl

## tango:Subject

- this document is `HUOAV008` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV008 smoke is false` uses `expression`.`IsNotTrue` with {value: ctx["smoke"]}
- `HUOAV008 operations is empty` uses `expression`.`Equals` with {value: ctx["operations"], target: 0}
- `HUOAV008 paths is empty` uses `expression`.`Equals` with {value: ctx["paths"], target: 0}

## tango:Cases

- in case of `HUOAV-008`
  1. `HUOAV008 smoke is false` is a general rule
  2. `HUOAV008 operations is empty` is an except rule
  3. `HUOAV008 paths is empty` is an except rule
  4. don't `HUOAV008 smoke is false` when `HUOAV008 operations is empty`
  5. don't `HUOAV008 smoke is false` when `HUOAV008 paths is empty`
