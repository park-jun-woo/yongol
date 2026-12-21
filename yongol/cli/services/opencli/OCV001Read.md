# OCV-001Read

A flow can read positional arguments and parser input under request and flags under both request and query. Diagnostic catalogs are injected only under request.

## tango:Subject

- this document is `OCV001Read` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Read command namespace` uses `expression`.`IsIn` with {value: ctx["root"], list: "request,query"}
- `OCV-001Read not a flow` uses `expression`.`NotEquals` with {value: ctx["kind"], target: "flow"}
- `OCV-001Read not a command` uses `expression`.`IsNotTrue` with {value: ctx["bound"]}
- `OCV-001Read flag` uses `expression`.`Equals` with {value: ctx["input"], target: "flag"}
- `OCV-001Read request input` uses `expression`.`IsNotEmpty` with {value: ctx["input"]}
- `OCV-001Read query` uses `expression`.`Equals` with {value: ctx["root"], target: "query"}
- `OCV-001Read catalog key` uses `expression`.`Equals` with {value: ctx["key"], target: "catalog"}
- `OCV-001Read no diagnostics` uses `expression`.`IsNotTrue` with {value: ctx["catalog"]}

## tango:Cases

- in case of `OCV-001Read`
  1. `OCV-001Read command namespace` is a general rule
  2. `OCV-001Read not a flow` is an except rule
  3. `OCV-001Read not a command` is an except rule
  4. `OCV-001Read flag` is an except rule
  5. `OCV-001Read request input` is an except rule
  6. `OCV-001Read query` is an except rule
  7. `OCV-001Read catalog key` is an except rule
  8. `OCV-001Read no diagnostics` is an except rule
  9. don't `OCV-001Read command namespace` when `OCV-001Read not a flow`
  10. don't `OCV-001Read command namespace` when `OCV-001Read not a command`
  11. don't `OCV-001Read command namespace` when `OCV-001Read flag`
  12. don't `OCV-001Read command namespace` when `OCV-001Read request input`
  13. don't `OCV-001Read request input` when `OCV-001Read query`
  14. don't `OCV-001Read catalog key` when `OCV-001Read query`
  15. don't `OCV-001Read command namespace` when `OCV-001Read catalog key`
  16. don't `OCV-001Read catalog key` when `OCV-001Read no diagnostics`
