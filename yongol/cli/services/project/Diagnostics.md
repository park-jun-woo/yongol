## tango:Subject

- this document is `Diagnostics` of `project`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `errors found` uses `expression`.`IsGreaterThan` with {value: ctx["checks"], target: 0}
- `warnings found` uses `expression`.`IsGreaterThan` with {value: ctx["lints"], target: 0}

## tango:Cases

- in case of `check failed`
  1. `errors found` is a general rule

- in case of `generation blocked`
  1. `errors found` is a general rule
  2. `warnings found` is a general rule
