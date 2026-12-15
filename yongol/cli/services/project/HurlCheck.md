## tango:Subject

- this document is `HurlCheck` of `project`

## tango:See

- see `engine` from `yongolcore/cli`

## tango:Provides

- provides `HurlCheck`
  1. do `engine`.`CheckSSOT` with {name: "hurl", args: ctx["request"]["paths"], query: ctx["query"]} into {checks: ctx["checks"]}
  2. do `engine`.`RejectCheck` when `check failed`
