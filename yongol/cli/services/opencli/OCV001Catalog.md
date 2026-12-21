# OCV-001Catalog

Diagnostic commands reserve the catalog input.

## tango:Subject

- this document is `OCV001Catalog` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Catalog diagnostics declared` uses `expression`.`IsGreaterThan` with {value: ctx["diagnostics"], target: 0}
- `OCV-001Catalog catalog free` uses `expression`.`IsEmpty` with {value: ctx["catalog"]}

## tango:Cases

- in case of `OCV-001Catalog`
  1. `OCV-001Catalog diagnostics declared` is a general rule
  2. `OCV-001Catalog catalog free` is an except rule
  3. don't `OCV-001Catalog diagnostics declared` when `OCV-001Catalog catalog free`
