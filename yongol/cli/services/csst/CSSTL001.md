## tango:Subject

- this document is `CSSTL001` of `csst`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `site inspected` uses `expression`.`IsGreaterThan` with {value: ctx["sites"], target: 0}
- `class referenced` uses `expression`.`IsTrue` with {value: ctx["referenced"]}
- `implementation names class` uses `expression`.`IsTrue` with {value: ctx["mentioned"]}

## tango:Cases

- in case of `CSSTL-001`
  1. `site inspected` is a general rule
  2. `class referenced` is an except rule
  3. `implementation names class` is an except rule
  4. don't `site inspected` when `class referenced`
  5. don't `site inspected` when `implementation names class`
