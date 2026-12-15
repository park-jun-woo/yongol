## tango:Subject

- this document is `TangoCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `TangoCheck`
  1. do `engine`.`CheckSSOT` with {name: "tango", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
