# OCV-001Help

The root help command receives parser errors through usage-error.

## tango:Subject

- this document is `OCV001Help` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Help reserved input occupied` uses `expression`.`IsNotEmpty` with {value: ctx["input"]}
- `OCV-001Help other command` uses `expression`.`NotEquals` with {value: ctx["command"], target: ctx["help"]}

## tango:Cases

- in case of `OCV-001Help`
  1. `OCV-001Help reserved input occupied` is a general rule
  2. `OCV-001Help other command` is an except rule
  3. don't `OCV-001Help reserved input occupied` when `OCV-001Help other command`
