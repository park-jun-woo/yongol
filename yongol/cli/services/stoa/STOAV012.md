# STOAV-012

data-action or data-logout names a GET OpenAPI operation

## tango:Subject

- this document is `STOAV012` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV012 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV012 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV012 operation found is false` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}

## tango:Cases

- in case of `STOAV-012`
  1. `STOAV012 method equals GET` is a general rule
  2. `STOAV012 attribute equals data-fetch` is an except rule
  3. `STOAV012 operation found is false` is an except rule
  4. don't `STOAV012 method equals GET` when `STOAV012 attribute equals data-fetch`
  5. don't `STOAV012 method equals GET` when `STOAV012 operation found is false`
