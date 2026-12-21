# TGMFV-004

TANGO document refers to tangostd/session, tangostd/cache or tangostd/file, but manifest.yaml has no session:, cache: or file: block for it

## tango:Subject

- this document is `TGMFV004` of `tgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMFV-004 backend outside declared` uses `expression`.`IsNotIn` with {value: ctx["backend"], list: ctx["declared"]}
- `TGMFV-004 backend outside builtins` uses `expression`.`IsNotIn` with {value: ctx["backend"], list: ctx["builtins"]}
- `TGMFV-004 not tangostd` uses `expression`.`IsNotTrue` with {value: ctx["standard"]}

## tango:Cases

- in case of `TGMFV-004`
  1. `TGMFV-004 backend outside declared` is a general rule
  2. `TGMFV-004 backend outside builtins` is an except rule
  3. `TGMFV-004 not tangostd` is an except rule
  4. don't `TGMFV-004 backend outside declared` when `TGMFV-004 backend outside builtins`
  5. don't `TGMFV-004 backend outside declared` when `TGMFV-004 not tangostd`
