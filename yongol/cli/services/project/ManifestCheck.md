## tango:Subject

- this document is `ManifestCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `ManifestCheck`
  1. do `engine`.`CheckSSOT` with {name: "manifest", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
