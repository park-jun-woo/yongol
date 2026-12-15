## tango:Subject

- this document is `StmlCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `StmlCheck`
  1. do `engine`.`CheckSSOT` with {name: "stml", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
