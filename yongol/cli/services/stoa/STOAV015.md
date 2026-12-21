# STOAV-015

data-action does not send a required request body field of its OpenAPI operation

## tango:Subject

- this document is `STOAV015` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV015 required field absent` uses `expression`.`IsNotTrue` with {value: ctx["fieldFound"]}
- `STOAV015 input found is false` uses `expression`.`IsNotTrue` with {value: ctx["inputFound"]}
- `STOAV015 bare is true` uses `expression`.`IsTrue` with {value: ctx["bare"]}
- `STOAV015 event property equals missing` uses `expression`.`IsTrue` with {value: ctx["eventPropertyMissing"]}
- `STOAV015 attribute absent from data-fetch,data-action` uses `expression`.`IsNotIn` with {value: ctx["attribute"], list: "data-fetch,data-action"}
- `STOAV015 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV015 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV015 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV015 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}

## tango:Cases

- in case of `STOAV-015`
  1. `STOAV015 required field absent` is a general rule
  2. `STOAV015 input found is false` is an except rule
  3. `STOAV015 bare is true` is an except rule
  4. `STOAV015 event property equals missing` is an except rule
  5. `STOAV015 attribute absent from data-fetch,data-action` is an except rule
  6. `STOAV015 attribute equals data-fetch` is an except rule
  7. `STOAV015 method equals GET` is an except rule
  8. `STOAV015 attribute equals data-action` is an except rule
  9. `STOAV015 method differs from GET` is an except rule
  10. don't `STOAV015 required field absent` when `STOAV015 input found is false`
  11. don't `STOAV015 required field absent` when `STOAV015 bare is true`
  12. don't `STOAV015 bare is true` when `STOAV015 event property equals missing`
  13. don't `STOAV015 required field absent` when `STOAV015 attribute absent from data-fetch,data-action`
  14. don't `STOAV015 required field absent` when `STOAV015 attribute equals data-fetch`
  15. don't `STOAV015 attribute equals data-fetch` when `STOAV015 method equals GET`
  16. don't `STOAV015 required field absent` when `STOAV015 attribute equals data-action`
  17. don't `STOAV015 attribute equals data-action` when `STOAV015 method differs from GET`
