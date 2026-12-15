## tango:Subject

- this document is `OpencliCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `OpencliCheck`
  1. do `engine`.`CheckSSOT` with {name: "opencli", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
