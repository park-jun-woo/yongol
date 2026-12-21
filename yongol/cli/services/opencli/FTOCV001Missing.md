# FTOCV-001Missing

Each feature operation needs a command in the controller.

## tango:Subject

- this document is `FTOCV001Missing` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTOCV-001Missing feature operation` uses `expression`.`IsTrue` with {value: true}
- `FTOCV-001Missing bound action` uses `expression`.`HasKey` with {value: ctx["actions"], key: ctx["operation"]}

## tango:Cases

- in case of `FTOCV-001Missing`
  1. `FTOCV-001Missing feature operation` is a general rule
  2. `FTOCV-001Missing bound action` is an except rule
  3. don't `FTOCV-001Missing feature operation` when `FTOCV-001Missing bound action`
