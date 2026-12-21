# OCV-001Short

A shorthand must be one printable ASCII character other than dash or equals and be unused.

## tango:Subject

- this document is `OCV001Short` of `opencli`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OCV-001Short invalid shorthand` uses `expression`.`IsTrue` with {value: true}
- `OCV-001Short printable ASCII` uses `expression`.`MatchesPattern` with {value: ctx["alias"], pattern: "^[!-~]$"}
- `OCV-001Short separator` uses `expression`.`IsIn` with {value: ctx["alias"], list: "-,="}
- `OCV-001Short occupied shorthand` uses `expression`.`HasKey` with {value: ctx["seen"], key: ctx["alias"]}

## tango:Cases

- in case of `OCV-001Short`
  1. `OCV-001Short invalid shorthand` is a general rule
  2. `OCV-001Short printable ASCII` is an except rule
  3. `OCV-001Short separator` is an except rule
  4. `OCV-001Short occupied shorthand` is an except rule
  5. don't `OCV-001Short invalid shorthand` when `OCV-001Short printable ASCII`
  6. don't `OCV-001Short printable ASCII` when `OCV-001Short separator`
  7. don't `OCV-001Short printable ASCII` when `OCV-001Short occupied shorthand`
