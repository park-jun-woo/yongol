## tango:Subject

- this document is `CSSTL002` of `csst`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `color token` uses `expression`.`Equals` with {value: ctx["namespace"], target: "color"}
- `color site missing` uses `expression`.`Equals` with {value: ctx["sites"], target: 0}
- `color reset` uses `expression`.`IsTrue` with {value: ctx["reset"]}
- `color subproperty` uses `expression`.`IsNotEmpty` with {value: ctx["sub"]}
- `color key missing` uses `expression`.`IsEmpty` with {value: ctx["key"]}
- `color referenced` uses `expression`.`IsTrue` with {value: ctx["used"]}

## tango:Cases

- in case of `CSSTL-002`
  1. `color token` is a general rule
  2. `color site missing` is an except rule
  3. `color reset` is an except rule
  4. `color subproperty` is an except rule
  5. `color key missing` is an except rule
  6. `color referenced` is an except rule
  7. don't `color token` when `color site missing`
  8. don't `color token` when `color reset`
  9. don't `color token` when `color subproperty`
  10. don't `color token` when `color key missing`
  11. don't `color token` when `color referenced`
