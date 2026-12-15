## tango:Subject

- this document is `OpenapiCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `OpenapiCheck`
  1. do `engine`.`CheckSSOT` with {name: "openapi", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
