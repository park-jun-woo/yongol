# OAPGV-002

request body schema leaves a property optional whose column is NOT NULL without a DEFAULT (the INSERT fails)

## tango:Subject

- this document is `OAPGV002` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-002 notNull` uses `expression`.`IsTrue` with {value: ctx["notNull"]}
- `OAPGV-002 hasDefault` uses `expression`.`IsTrue` with {value: ctx["hasDefault"]}
- `OAPGV-002 identity` uses `expression`.`IsTrue` with {value: ctx["identity"]}
- `OAPGV-002 serial` uses `expression`.`MatchesPattern` with {value: ctx["rawType"], pattern: "^serial"}
- `OAPGV-002 readOnly` uses `expression`.`IsTrue` with {value: ctx["readOnly"]}
- `OAPGV-002 required` uses `expression`.`IsTrue` with {value: ctx["required"]}
- `OAPGV-002 not inlineProperty` uses `expression`.`IsNotTrue` with {value: ctx["inlineProperty"]}

## tango:Cases

- in case of `OAPGV-002`
  1. `OAPGV-002 notNull` is a general rule
  2. `OAPGV-002 hasDefault` is an except rule
  3. `OAPGV-002 identity` is an except rule
  4. `OAPGV-002 serial` is an except rule
  5. `OAPGV-002 readOnly` is an except rule
  6. `OAPGV-002 required` is an except rule
  7. `OAPGV-002 not inlineProperty` is an except rule
  8. don't `OAPGV-002 notNull` when `OAPGV-002 hasDefault`
  9. don't `OAPGV-002 notNull` when `OAPGV-002 identity`
  10. don't `OAPGV-002 notNull` when `OAPGV-002 serial`
  11. don't `OAPGV-002 notNull` when `OAPGV-002 readOnly`
  12. don't `OAPGV-002 notNull` when `OAPGV-002 required`
  13. don't `OAPGV-002 notNull` when `OAPGV-002 not inlineProperty`
