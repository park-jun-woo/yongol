# HUOAL-001

OpenAPI operation declares a status that no Hurl request to it expects

## tango:Subject

- this document is `HUOAL001` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAL001 status untested` uses `expression`.`IsNotTrue` with {value: ctx["expected"]}
- `HUOAL001 called is false` uses `expression`.`IsNotTrue` with {value: ctx["called"]}
- `HUOAL001 status length differs from 3` uses `expression`.`NotEquals` with {value: ctx["statusLength"], target: 3}
- `HUOAL001 numeric is false` uses `expression`.`IsNotTrue` with {value: ctx["numeric"]}
- `HUOAL001 status number at least 500` uses `expression`.`IsAtLeast` with {value: ctx["statusNumber"], target: 500}

## tango:Cases

- in case of `HUOAL-001`
  1. `HUOAL001 status untested` is a general rule
  2. `HUOAL001 called is false` is an except rule
  3. `HUOAL001 status length differs from 3` is an except rule
  4. `HUOAL001 numeric is false` is an except rule
  5. `HUOAL001 status number at least 500` is an except rule
  6. don't `HUOAL001 status untested` when `HUOAL001 called is false`
  7. don't `HUOAL001 status untested` when `HUOAL001 status length differs from 3`
  8. don't `HUOAL001 status untested` when `HUOAL001 numeric is false`
  9. don't `HUOAL001 status untested` when `HUOAL001 status number at least 500`
