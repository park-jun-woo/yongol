# OCV-001Argument

An argument needs a nonempty unique name.

## tango:Subject

- this document is `OCV001Argument` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Argument invalid argument` uses `expression`.`IsTrue` with {value: true}
- `OCV-001Argument named argument` uses `expression`.`IsNotEmpty` with {value: ctx["name"]}
- `OCV-001Argument occupied name` uses `expression`.`HasKey` with {value: ctx["seen"], key: ctx["name"]}

## tango:Cases

- in case of `OCV-001Argument`
  1. `OCV-001Argument invalid argument` is a general rule
  2. `OCV-001Argument named argument` is an except rule
  3. `OCV-001Argument occupied name` is an except rule
  4. don't `OCV-001Argument invalid argument` when `OCV-001Argument named argument`
  5. don't `OCV-001Argument named argument` when `OCV-001Argument occupied name`
