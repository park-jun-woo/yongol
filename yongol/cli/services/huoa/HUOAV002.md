# HUOAV-002

Hurl expects a status that the called OpenAPI operation does not declare

## tango:Subject

- this document is `HUOAV002` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV002 response found is true` uses `expression`.`IsTrue` with {value: ctx["responseFound"]}
- `HUOAV002 operation found is false` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}
- `HUOAV002 status any is true` uses `expression`.`IsTrue` with {value: ctx["statusAny"]}
- `HUOAV002 declared response is true` uses `expression`.`IsTrue` with {value: ctx["declaredResponse"]}

## tango:Cases

- in case of `HUOAV-002`
  1. `HUOAV002 response found is true` is a general rule
  2. `HUOAV002 operation found is false` is an except rule
  3. `HUOAV002 status any is true` is an except rule
  4. `HUOAV002 declared response is true` is an except rule
  5. don't `HUOAV002 response found is true` when `HUOAV002 operation found is false`
  6. don't `HUOAV002 response found is true` when `HUOAV002 status any is true`
  7. don't `HUOAV002 response found is true` when `HUOAV002 declared response is true`
