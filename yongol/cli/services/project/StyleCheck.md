## tango:Subject

- this document is `StyleCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `StyleCheck`
  1. do `engine`.`CheckSSOT` with {name: "style", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
