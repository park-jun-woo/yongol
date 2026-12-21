# OCV-001Status

An exit status can be assigned only once in the same scope.

## tango:Subject

- this document is `OCV001Status` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Status repeated status` uses `expression`.`HasKey` with {value: ctx["seen"], key: ctx["status"]}

## tango:Cases

- in case of `OCV-001Status`
  1. `OCV-001Status repeated status` is a general rule
