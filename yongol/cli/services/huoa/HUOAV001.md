# HUOAV-001

Hurl request to {{host}} matches no OpenAPI operation (no route for its path, or no operation for its method)

## tango:Subject

- this document is `HUOAV001` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV001 operation found is false` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}
- `HUOAV001 status belongs to 404,405` uses `expression`.`IsIn` with {value: ctx["status"], list: "404,405"}
- `HUOAV001 status any is true` uses `expression`.`IsTrue` with {value: ctx["statusAny"]}

## tango:Cases

- in case of `HUOAV-001`
  1. `HUOAV001 operation found is false` is a general rule
  2. `HUOAV001 status belongs to 404,405` is an except rule
  3. `HUOAV001 status any is true` is an except rule
  4. don't `HUOAV001 operation found is false` when `HUOAV001 status belongs to 404,405`
  5. don't `HUOAV001 status belongs to 404,405` when `HUOAV001 status any is true`
