## tango:Subject

- this document is `CSSTL003` of `csst`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `font token` uses `expression`.`Equals` with {value: ctx["namespace"], target: "font"}
- `font site missing` uses `expression`.`Equals` with {value: ctx["sites"], target: 0}
- `font reset` uses `expression`.`IsTrue` with {value: ctx["reset"]}
- `font subproperty` uses `expression`.`IsNotEmpty` with {value: ctx["sub"]}
- `font key missing` uses `expression`.`IsEmpty` with {value: ctx["key"]}
- `font referenced` uses `expression`.`IsTrue` with {value: ctx["used"]}
- `default sans` uses `expression`.`Equals` with {value: ctx["key"], target: "sans"}
- `default mono` uses `expression`.`Equals` with {value: ctx["key"], target: "mono"}

## tango:Cases

- in case of `CSSTL-003`
  1. `font token` is a general rule
  2. `font site missing` is an except rule
  3. `font reset` is an except rule
  4. `font subproperty` is an except rule
  5. `font key missing` is an except rule
  6. `font referenced` is an except rule
  7. `default sans` is an except rule
  8. `default mono` is an except rule
  9. don't `font token` when `font site missing`
  10. don't `font token` when `font reset`
  11. don't `font token` when `font subproperty`
  12. don't `font token` when `font key missing`
  13. don't `font token` when `font referenced`
  14. don't `font token` when `default sans`
  15. don't `font token` when `default mono`
