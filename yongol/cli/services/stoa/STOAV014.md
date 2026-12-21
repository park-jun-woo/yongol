# STOAV-014

fetch or action does not fill a path parameter or required query parameter of its OpenAPI operation in data-in

## tango:Subject

- this document is `STOAV014` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV014 parameter not supplied` uses `expression`.`IsNotTrue` with {value: ctx["inputFound"]}
- `STOAV014 location absent from path,query` uses `expression`.`IsNotIn` with {value: ctx["location"], list: "path,query"}
- `STOAV014 location equals query` uses `expression`.`Equals` with {value: ctx["location"], target: "query"}
- `STOAV014 required is true` uses `expression`.`IsTrue` with {value: ctx["required"]}
- `STOAV014 attribute absent from data-fetch,data-action` uses `expression`.`IsNotIn` with {value: ctx["attribute"], list: "data-fetch,data-action"}
- `STOAV014 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV014 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV014 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV014 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}

## tango:Cases

- in case of `STOAV-014`
  1. `STOAV014 parameter not supplied` is a general rule
  2. `STOAV014 location absent from path,query` is an except rule
  3. `STOAV014 location equals query` is an except rule
  4. `STOAV014 required is true` is an except rule
  5. `STOAV014 attribute absent from data-fetch,data-action` is an except rule
  6. `STOAV014 attribute equals data-fetch` is an except rule
  7. `STOAV014 method equals GET` is an except rule
  8. `STOAV014 attribute equals data-action` is an except rule
  9. `STOAV014 method differs from GET` is an except rule
  10. don't `STOAV014 parameter not supplied` when `STOAV014 location absent from path,query`
  11. don't `STOAV014 parameter not supplied` when `STOAV014 location equals query`
  12. don't `STOAV014 location equals query` when `STOAV014 required is true`
  13. don't `STOAV014 parameter not supplied` when `STOAV014 attribute absent from data-fetch,data-action`
  14. don't `STOAV014 parameter not supplied` when `STOAV014 attribute equals data-fetch`
  15. don't `STOAV014 attribute equals data-fetch` when `STOAV014 method equals GET`
  16. don't `STOAV014 parameter not supplied` when `STOAV014 attribute equals data-action`
  17. don't `STOAV014 attribute equals data-action` when `STOAV014 method differs from GET`
