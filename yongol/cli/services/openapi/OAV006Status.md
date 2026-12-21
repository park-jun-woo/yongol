# OAV-006Status

Apply the generated JSON error contract to 400 through 599, 4XX, 5XX and default.

## tango:Subject

- this document is `OAV006Status` of `openapi`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAV-006Status response` uses `expression`.`IsTrue` with {value: true}
- `OAV-006Status below range` uses `expression`.`IsLessThan` with {value: ctx["number"], target: 400}
- `OAV-006Status above range` uses `expression`.`IsAtLeast` with {value: ctx["number"], target: 600}
- `OAV-006Status error group or fallback` uses `expression`.`IsIn` with {value: ctx["status"], list: "4XX,5XX,DEFAULT"}

## tango:Cases

- in case of `OAV-006Status`
  1. `OAV-006Status response` is a general rule
  2. `OAV-006Status below range` is an except rule
  3. `OAV-006Status above range` is an except rule
  4. `OAV-006Status error group or fallback` is an except rule
  5. don't `OAV-006Status response` when `OAV-006Status below range`
  6. don't `OAV-006Status response` when `OAV-006Status above range`
  7. don't `OAV-006Status below range` when `OAV-006Status error group or fallback`
  8. don't `OAV-006Status above range` when `OAV-006Status error group or fallback`
