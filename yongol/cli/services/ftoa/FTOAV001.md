# FTOAV-001

features op names an operationId that no OpenAPI operation of its app has

## tango:Subject

- this document is `FTOAV001` of `ftoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTOAV001 operation absent from api` uses `expression`.`IsNotTrue` with {value: ctx["apiFound"]}
- `FTOAV001 operation id is empty` uses `expression`.`IsEmpty` with {value: ctx["operationID"]}

## tango:Cases

- in case of `FTOAV-001`
  1. `FTOAV001 operation absent from api` is a general rule
  2. `FTOAV001 operation id is empty` is an except rule
  3. don't `FTOAV001 operation absent from api` when `FTOAV001 operation id is empty`
