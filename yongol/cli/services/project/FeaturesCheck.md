## tango:Subject

- this document is `FeaturesCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `FeaturesCheck`
  1. do `engine`.`CheckSSOT` with {name: "features", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
