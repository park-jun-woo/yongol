# OCV-001Flag

Flag names cannot start with a dash, contain separators or collide with inputs and built-ins.

## tango:Subject

- this document is `OCV001Flag` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Flag invalid flag` uses `expression`.`IsTrue` with {value: true}
- `OCV-001Flag valid flag name` uses `expression`.`MatchesPattern` with {value: ctx["name"], pattern: "^[^-= \\t\\r\\n][^= \\t\\r\\n]*$"}
- `OCV-001Flag occupied name` uses `expression`.`HasKey` with {value: ctx["seen"], key: ctx["name"]}

## tango:Cases

- in case of `OCV-001Flag`
  1. `OCV-001Flag invalid flag` is a general rule
  2. `OCV-001Flag valid flag name` is an except rule
  3. `OCV-001Flag occupied name` is an except rule
  4. don't `OCV-001Flag invalid flag` when `OCV-001Flag valid flag name`
  5. don't `OCV-001Flag valid flag name` when `OCV-001Flag occupied name`
