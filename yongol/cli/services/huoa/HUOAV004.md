# HUOAV-004

Hurl sends no body to an operation whose request body is required, yet expects a 2xx status

## tango:Subject

- this document is `HUOAV004` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV004 required body is true` uses `expression`.`IsTrue` with {value: ctx["requiredBody"]}
- `HUOAV004 status class differs from 2` uses `expression`.`NotEquals` with {value: ctx["statusClass"], target: 2}
- `HUOAV004 operation found is false` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}
- `HUOAV004 request body is true` uses `expression`.`IsTrue` with {value: ctx["requestBody"]}

## tango:Cases

- in case of `HUOAV-004`
  1. `HUOAV004 required body is true` is a general rule
  2. `HUOAV004 status class differs from 2` is an except rule
  3. `HUOAV004 operation found is false` is an except rule
  4. `HUOAV004 request body is true` is an except rule
  5. don't `HUOAV004 required body is true` when `HUOAV004 status class differs from 2`
  6. don't `HUOAV004 required body is true` when `HUOAV004 operation found is false`
  7. don't `HUOAV004 required body is true` when `HUOAV004 request body is true`
