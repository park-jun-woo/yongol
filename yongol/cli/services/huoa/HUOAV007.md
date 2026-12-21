# HUOAV-007

tests/smoke.hurl has no request that calls an OpenAPI operation

## tango:Subject

- this document is `HUOAV007` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV007 called is false` uses `expression`.`IsNotTrue` with {value: ctx["called"]}
- `HUOAV007 smoke is false` uses `expression`.`IsNotTrue` with {value: ctx["smoke"]}

## tango:Cases

- in case of `HUOAV-007`
  1. `HUOAV007 called is false` is a general rule
  2. `HUOAV007 smoke is false` is an except rule
  3. don't `HUOAV007 called is false` when `HUOAV007 smoke is false`
