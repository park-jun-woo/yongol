## tango:Subject

- this document is `DdlCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `DdlCheck`
  1. do `engine`.`CheckSSOT` with {name: "ddl", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
