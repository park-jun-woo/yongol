## tango:Subject

- this document is `Gen` of `project`

## tango:See

- see `engine` from `yongolcore/cli`
- see `expression` from `tangostd/expression`

## tango:Rules

- `output path present` uses `expression`.`IsNotEmpty` with {value: ctx["query"]["out"]}

## tango:Cases

- in case of `manual requested`
  1. `output path present` is a general rule

## tango:Provides

- provides `Gen`
  1. do `engine`.`InspectGeneration` with {args: ctx["request"]["paths"]} into {project: ctx["project"], checks: ctx["checks"], lints: ctx["lints"]}
  2. do `engine`.`RefuseGeneration` with {checks: ctx["checks"], lints: ctx["lints"]} when `generation blocked`
  3. do `engine`.`Generate` with {project: ctx["project"], args: ctx["request"]["paths"]}
  4. do `engine`.`ExportManual` with {args: ctx["request"]["paths"], out: ctx["query"]["out"]} when `manual requested`
