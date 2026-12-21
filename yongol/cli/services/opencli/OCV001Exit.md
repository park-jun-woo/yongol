# OCV-001Exit

OK uses zero. Failures use exit codes from 1 to 255.

## tango:Subject

- this document is `OCV001Exit` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Exit invalid exit` uses `expression`.`IsTrue` with {value: true}
- `OCV-001Exit success` uses `expression`.`Equals` with {value: ctx["status"], target: "OK"}
- `OCV-001Exit nonzero` uses `expression`.`NotEquals` with {value: ctx["code"], target: 0}
- `OCV-001Exit failure` uses `expression`.`NotEquals` with {value: ctx["status"], target: "OK"}
- `OCV-001Exit below failure range` uses `expression`.`IsLessThan` with {value: ctx["code"], target: 1}
- `OCV-001Exit above failure range` uses `expression`.`IsGreaterThan` with {value: ctx["code"], target: 255}

## tango:Cases

- in case of `OCV-001Exit`
  1. `OCV-001Exit invalid exit` is a general rule
  2. `OCV-001Exit success` is an except rule
  3. `OCV-001Exit nonzero` is an except rule
  4. `OCV-001Exit failure` is an except rule
  5. `OCV-001Exit below failure range` is an except rule
  6. `OCV-001Exit above failure range` is an except rule
  7. don't `OCV-001Exit invalid exit` when `OCV-001Exit success`
  8. don't `OCV-001Exit success` when `OCV-001Exit nonzero`
  9. don't `OCV-001Exit invalid exit` when `OCV-001Exit failure`
  10. don't `OCV-001Exit failure` when `OCV-001Exit below failure range`
  11. don't `OCV-001Exit failure` when `OCV-001Exit above failure range`
