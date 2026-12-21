# OAV-004Methods

The router compares parameter names only within the same HTTP method.

## tango:Subject

- this document is `OAV004Methods` of `openapi`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAV-004Methods common method` uses `expression`.`IsNotEmpty` with {value: ctx["methods"]}

## tango:Cases

- in case of `OAV-004Methods`
  1. `OAV-004Methods common method` is a general rule
