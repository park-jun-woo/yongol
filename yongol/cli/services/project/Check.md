## tango:Subject

- this document is `Check` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `Check`
  1. do `engine`.`CheckProject` with {args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
