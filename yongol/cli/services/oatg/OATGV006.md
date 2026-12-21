# OATGV-006

response do of an operation document writes a value whose type (or string format) does not fit the response schema property it fills

For a literal, sourceFormats lists the formats it parses in. For a field it contains its declared format.

## tango:Subject

- this document is `OATGV006` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGV-006 known schema` uses `expression`.`IsNotEmpty` with {value: ctx["target"]}
- `OATGV-006 unknown value` uses `expression`.`IsEmpty` with {value: ctx["source"]}
- `OATGV-006 null` uses `expression`.`Equals` with {value: ctx["source"], target: "null"}
- `OATGV-006 same type` uses `expression`.`Equals` with {value: ctx["source"], target: ctx["target"]}
- `OATGV-006 format not available` uses `expression`.`IsNotIn` with {value: ctx["format"], list: ctx["sourceFormats"]}
- `OATGV-006 not textual` uses `expression`.`NotEquals` with {value: ctx["target"], target: "string"}
- `OATGV-006 untyped format` uses `expression`.`IsNotIn` with {value: ctx["format"], list: "date,date-time,uuid"}
- `OATGV-006 integer input` uses `expression`.`Equals` with {value: ctx["source"], target: "integer"}
- `OATGV-006 not number` uses `expression`.`NotEquals` with {value: ctx["target"], target: "number"}

## tango:Cases

- in case of `OATGV-006`
  1. `OATGV-006 known schema` is a general rule
  2. `OATGV-006 unknown value` is an except rule
  3. `OATGV-006 null` is an except rule
  4. `OATGV-006 same type` is an except rule
  5. `OATGV-006 format not available` is an except rule
  6. `OATGV-006 not textual` is an except rule
  7. `OATGV-006 untyped format` is an except rule
  8. `OATGV-006 integer input` is an except rule
  9. `OATGV-006 not number` is an except rule
  10. don't `OATGV-006 known schema` when `OATGV-006 unknown value`
  11. don't `OATGV-006 known schema` when `OATGV-006 null`
  12. don't `OATGV-006 known schema` when `OATGV-006 same type`
  13. don't `OATGV-006 same type` when `OATGV-006 format not available`
  14. don't `OATGV-006 format not available` when `OATGV-006 not textual`
  15. don't `OATGV-006 format not available` when `OATGV-006 untyped format`
  16. don't `OATGV-006 known schema` when `OATGV-006 integer input`
  17. don't `OATGV-006 integer input` when `OATGV-006 not number`
