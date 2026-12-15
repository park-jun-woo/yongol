## tango:Subject

- this document is `Help` of `reference`

## tango:See

- see `engine` from `yongolcore/cli`
- see `expression` from `tangostd/expression`

## tango:Rules

- `invocation error` uses `expression`.`IsNotEmpty` with {value: ctx["request"]["usage-error"]}

## tango:Cases

- in case of `invalid invocation`
  1. `invocation error` is a general rule

## tango:Provides

- provides `Help`
  1. do `engine`.`ReportUsage` with {problem: ctx["request"]["usage-error"]} when `invalid invocation`
  2. do `engine`.`Overview` unless `invalid invocation`
