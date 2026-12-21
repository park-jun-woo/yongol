# OCV-001Source

Only environment variables are supported as alternative flag sources.

## tango:Subject

- this document is `OCV001Source` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Source unsupported source` uses `expression`.`NotEquals` with {value: ctx["source"], target: "$ENV"}

## tango:Cases

- in case of `OCV-001Source`
  1. `OCV-001Source unsupported source` is a general rule
