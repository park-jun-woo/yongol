## tango:Subject

- this document is `ModelsCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `ModelsCheck`
  1. do `engine`.`CheckSSOT` with {name: "models", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
