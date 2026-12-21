# OCV-001Name

Command segments and aliases must be unique within a parent command.

## tango:Subject

- this document is `OCV001Name` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Name invalid command` uses `expression`.`IsTrue` with {value: true}
- `OCV-001Name valid segment` uses `expression`.`MatchesPattern` with {value: ctx["name"], pattern: "^[^- \\t\\r\\n][^ \\t\\r\\n]*$"}
- `OCV-001Name occupied path` uses `expression`.`HasKey` with {value: ctx["seen"], key: ctx["path"]}

## tango:Cases

- in case of `OCV-001Name`
  1. `OCV-001Name invalid command` is a general rule
  2. `OCV-001Name valid segment` is an except rule
  3. `OCV-001Name occupied path` is an except rule
  4. don't `OCV-001Name invalid command` when `OCV-001Name valid segment`
  5. don't `OCV-001Name valid segment` when `OCV-001Name occupied path`
